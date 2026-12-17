package r0pilot

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/sherzot/nexora/internal/admission"
	"github.com/sherzot/nexora/internal/platform/localpeer"
	"github.com/sherzot/nexora/internal/r0security"
	"io"
	"net"
	"os"
	"path/filepath"
	"sync/atomic"
	"time"
)

type Response struct {
	Version     int    `json:"version"`
	Code        string `json:"code"`
	Disposition string `json:"disposition,omitempty"`
	Token       string `json:"token,omitempty"`
	Run         string `json:"run,omitempty"`
	Evidence    string `json:"evidence,omitempty"`
	Replay      bool   `json:"replay,omitempty"`
}

func ValidLocale(locale string) bool {
	return locale == "uz" || locale == "en" || locale == "ja" || locale == "ru"
}

// Locale changes presentation only, never canonical request or owner identity.
func Message(code, locale string) string {
	catalog := map[string][4]string{
		"OK":                 {"So‘rov tasdiqlandi.", "Request confirmed.", "要求を確認しました。", "Запрос подтверждён."},
		"READY":              {"Xizmat tayyor; yangi qabul hali yopiq.", "Ready; new admission remains closed.", "準備完了。新規受付はまだ閉じています。", "Готово; новый приём пока закрыт."},
		"UNKNOWN":            {"Natija noma’lum; aynan shu token bilan tekshiring.", "Outcome unknown; reconcile the same token.", "結果は不明です。同じトークンで照会してください。", "Результат неизвестен; проверьте тот же токен."},
		"DENIED":             {"Amaldagi ruxsat yoki qabul sharti bajarilmadi.", "Current permission or admission condition not satisfied.", "現在の権限または受付条件を満たしていません。", "Текущее разрешение или условие приёма не выполнено."},
		"INVALID":            {"So‘rov formati noto‘g‘ri.", "Invalid request format.", "要求形式が不正です。", "Неверный формат запроса."},
		"CONFIGURATION":      {"Maxfiy sozlama tekshiruvdan o‘tmadi.", "Private configuration rejected.", "非公開設定を検証できません。", "Закрытая конфигурация отклонена."},
		"UNAVAILABLE":        {"Xizmat hozir mavjud emas.", "Service currently unavailable.", "現在サービスを利用できません。", "Сервис сейчас недоступен."},
		"CONTINUITY_BLOCKED": {"Dalillar uzluksizligi tasdiqlanmadi; qabul yopiq.", "Evidence continuity not established; admission closed.", "証跡の連続性を確認できないため受付を停止しました。", "Непрерывность доказательств не подтверждена; приём закрыт."},
		"CONFLICT":           {"Token boshqa mazmundagi so‘rovga bog‘langan.", "Token is bound to different material intent.", "トークンは異なる要求内容に紐付いています。", "Токен связан с другим содержанием запроса."},
		"INITIALIZED":        {"Yangi mahalliy dalil ombori yaratildi; qabul yopiq.", "Fresh local evidence store initialized; admission closed.", "新しいローカル証跡領域を初期化しました。受付は閉じています。", "Новое локальное хранилище доказательств создано; приём закрыт."},
		"OPENED":             {"Aniq Created-only qabul qarori qayd etildi.", "Exact Created-only admission decision recorded.", "Createdのみを許可する受付判断を記録しました。", "Решение о приёме только в Created записано."},
		"USAGE_PILOT":        {"Foydalanish: serve <settings> <uz|en|ja|ru> yoki call <socket> <request> <til>.", "Usage: serve <settings> <uz|en|ja|ru> or call <socket> <request> <locale>.", "使用法: serve <settings> <uz|en|ja|ru> または call <socket> <request> <言語>。", "Использование: serve <settings> <uz|en|ja|ru> или call <socket> <request> <язык>."},
		"USAGE_ADMIN":        {"Foydalanish: init <admin-settings> <til> yoki open <admin-settings> <generation> <til>.", "Usage: init <admin-settings> <locale> or open <admin-settings> <generation> <locale>.", "使用法: init <admin-settings> <言語> または open <admin-settings> <generation> <言語>。", "Использование: init <admin-settings> <язык> или open <admin-settings> <generation> <язык>."},
	}
	index := map[string]int{"uz": 0, "en": 1, "ja": 2, "ru": 3}
	if !ValidLocale(locale) {
		return "INVALID_LOCALE"
	}
	messages, ok := catalog[code]
	if !ok {
		return "UNKNOWN_MESSAGE_CODE"
	}
	return messages[index[locale]]
}
func response(r admission.Result, e error) Response {
	out := Response{Version: 1, Code: "OK", Disposition: r.Disposition, Token: r.Token, Evidence: r.EvidenceRef, Replay: r.Replay}
	if !r.Record.IsZero() {
		out.Run = r.Record.ID().String()
	}
	if e != nil {
		out = Response{Version: 1, Code: "UNAVAILABLE"}
		switch {
		case errors.Is(e, admission.ErrUnknown):
			out.Code = "UNKNOWN"
		case errors.Is(e, admission.ErrContinuity):
			out.Code = "CONTINUITY_BLOCKED"
		case errors.Is(e, admission.ErrConflict):
			out.Code = "CONFLICT"
		case errors.Is(e, admission.ErrDenied):
			out.Code = "DENIED"
		case errors.Is(e, ErrInput) || errors.Is(e, admission.ErrInput):
			out.Code = "INVALID"
		}
	}
	return out
}

// FailureCode preserves unknown-versus-denied semantics across both CLIs while
// keeping private SQL, configuration and transport diagnostics off the wire.
func FailureCode(e error) string { return response(admission.Result{}, e).Code }
func peerAccount(c *net.UnixConn, s Settings) (r0security.Account, error) {
	p, e := localpeer.Read(c)
	if e != nil || p.UID != s.UID || p.GID != s.GID {
		return r0security.Account{}, admission.ErrDenied
	}
	return r0security.Account{UID: p.UID, GID: p.GID}, nil
}

// Serve admits one bounded operation at a time. Every accepted peer is read from
// the kernel before any request body or protected owner lookup is processed.
func Serve(ctx context.Context, s Settings, ready func(string, string)) error {
	p, e := NewPilot(s)
	if e != nil {
		return e
	}
	defer p.Close()
	path := filepath.Join(s.SocketRoot, "p-"+p.generation[:16]+".sock")
	if privateDirectory(s.SocketRoot) != nil || len(path) > 103 {
		return ErrSettings
	}
	if _, e = os.Lstat(path); !os.IsNotExist(e) {
		return ErrSettings
	}
	listener, e := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
	if e != nil {
		return e
	}
	listener.SetUnlinkOnClose(false)
	defer listener.Close()
	if e = os.Chmod(path, 0600); e != nil {
		return e
	}
	done := make(chan struct{})
	defer close(done)
	go func() {
		select {
		case <-ctx.Done():
			listener.Close()
		case <-done:
		}
	}()
	if ready != nil {
		ready(path, p.generation)
	}
	var busy atomic.Bool
	finished := make(chan struct{}, 1)
	for {
		c, e := listener.AcceptUnix()
		if e != nil {
			if ctx.Err() != nil {
				if busy.Load() {
					select {
					case <-finished:
					case <-time.After(11 * time.Second):
						return admission.ErrUnknown
					}
				}
				return nil
			}
			return e
		}
		c.SetDeadline(time.Now().Add(10 * time.Second))
		account, e := peerAccount(c, s)
		if e != nil {
			json.NewEncoder(c).Encode(response(admission.Result{}, e))
			c.Close()
			continue
		}
		if !busy.CompareAndSwap(false, true) {
			json.NewEncoder(c).Encode(response(admission.Result{}, admission.ErrUnavailable))
			c.Close()
			continue
		}
		go func() {
			defer func() { c.Close(); finished <- struct{}{}; busy.Store(false) }()
			// Drain a previous completion notification before this operation starts.
			select {
			case <-finished:
			default:
			}
			b, e := io.ReadAll(io.LimitReader(c, 16385))
			if e != nil {
				json.NewEncoder(c).Encode(response(admission.Result{}, ErrInput))
				return
			}
			request, e := DecodeRequest(b)
			if e != nil {
				json.NewEncoder(c).Encode(response(admission.Result{}, e))
				return
			}
			r, e := p.Handle(ctx, account, request)
			json.NewEncoder(c).Encode(response(r, e))
		}()
	}
}
func Call(ctx context.Context, path string, r Request) (Response, error) {
	var out Response
	if privateDirectory(filepath.Dir(path)) != nil {
		return out, ErrSettings
	}
	info, e := os.Lstat(path)
	if e != nil || info.Mode()&os.ModeSocket == 0 || info.Mode().Perm() != 0600 {
		return out, ErrSettings
	}
	b, e := EncodeRequest(r)
	if e != nil {
		return out, e
	}
	raw, e := (&net.Dialer{}).DialContext(ctx, "unix", path)
	if e != nil {
		return out, ErrTransport
	}
	defer raw.Close()
	c, ok := raw.(*net.UnixConn)
	if !ok {
		return out, ErrTransport
	}
	c.SetDeadline(time.Now().Add(10 * time.Second))
	if n, e := c.Write(b); e != nil || n != len(b) {
		return out, admission.ErrUnknown
	}
	if e = c.CloseWrite(); e != nil {
		return out, admission.ErrUnknown
	}
	data, e := io.ReadAll(io.LimitReader(c, 32769))
	if e != nil || len(data) > 32768 || json.Unmarshal(data, &out) != nil || out.Version != 1 {
		return Response{}, admission.ErrUnknown
	}
	return out, nil
}

// An administrative CLI also verifies its actual local kernel account; the
// current owner policy remains independently required. This is not human or
// executable attestation and cannot isolate hostile processes sharing the UID.
func localAdminAccount(s Settings) (r0security.Account, error) {
	suffix, e := entropy(8)
	if e != nil {
		return r0security.Account{}, e
	}
	path := filepath.Join(s.SocketRoot, "a-"+suffix+".sock")
	if privateDirectory(s.SocketRoot) != nil || len(path) > 103 {
		return r0security.Account{}, ErrSettings
	}
	listener, e := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
	if e != nil {
		return r0security.Account{}, e
	}
	listener.SetUnlinkOnClose(false)
	defer listener.Close()
	if e = os.Chmod(path, 0600); e != nil {
		return r0security.Account{}, e
	}
	client, e := net.DialUnix("unix", nil, &net.UnixAddr{Name: path, Net: "unix"})
	if e != nil {
		return r0security.Account{}, e
	}
	defer client.Close()
	server, e := listener.AcceptUnix()
	if e != nil {
		return r0security.Account{}, e
	}
	defer server.Close()
	return peerAccount(server, s)
}
