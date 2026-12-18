package r1pilot

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/sherzot/nexora/internal/inference"
	"github.com/sherzot/nexora/internal/platform/localpeer"
	"io"
	"net"
	"os"
	"path/filepath"
	"sync"
	"syscall"
	"time"
)

type Account struct{ UID, GID uint32 }
type Response struct {
	Version int              `json:"version"`
	Code    string           `json:"code"`
	Message string           `json:"message,omitempty"`
	Result  inference.Result `json:"result"`
}

func FailureCode(e error) string {
	switch {
	case e == nil:
		return "OK"
	case errors.Is(e, inference.ErrUnknown):
		return "UNKNOWN"
	case errors.Is(e, inference.ErrContinuity):
		return "CONTINUITY_BLOCKED"
	case errors.Is(e, inference.ErrConflict):
		return "CONFLICT"
	case errors.Is(e, inference.ErrInvalid):
		return "INVALID"
	case errors.Is(e, inference.ErrCapacity):
		return "CAPACITY"
	case errors.Is(e, inference.ErrBusy):
		return "BUSY"
	case errors.Is(e, inference.ErrDenied):
		return "DENIED"
	default:
		return "UNAVAILABLE"
	}
}
func ValidLocale(l string) bool { return l == "uz" || l == "en" || l == "ja" || l == "ru" }

var catalog = map[string][4]string{
	"TLS_VERIFIED": {"TLS va server identifikatori tekshirildi.", "TLS and server identity verified.", "TLS とサーバー識別情報を確認しました。", "TLS и идентификатор сервера проверены."},
	"OK":           {"Bajarildi", "Completed", "完了", "Выполнено"}, "UNKNOWN": {"Natija noma’lum", "Outcome unknown", "結果不明", "Результат неизвестен"}, "DENIED": {"Ruxsat berilmadi", "Denied", "拒否", "Отказано"}, "INVALID": {"Noto‘g‘ri so‘rov", "Invalid request", "無効な要求", "Неверный запрос"}, "UNAVAILABLE": {"Xizmat mavjud emas", "Unavailable", "利用不可", "Недоступно"}, "CONTINUITY_BLOCKED": {"Dalillar uzluksizligi buzilgan", "Continuity blocked", "継続性確認失敗", "Непрерывность нарушена"}, "CONFLICT": {"So‘rov mos kelmadi", "Request conflict", "要求競合", "Конфликт запроса"}, "CAPACITY": {"Limit tugagan", "Capacity exhausted", "上限到達", "Лимит исчерпан"}, "BUSY": {"Band", "Busy", "処理中", "Занято"}, "READY": {"Tayyor", "Ready", "準備完了", "Готово"}, "OPENED": {"Sessiya ochildi", "Session opened", "セッション開始", "Сессия открыта"}, "INITIALIZED": {"Boshlang‘ich holat yaratildi", "Initialized", "初期化済み", "Инициализировано"}, "USAGE_PILOT": {"Foydalanish: serve sozlamalar til | call socket so‘rov til", "Usage: serve settings locale | call socket request locale", "使用法: serve 設定 言語 | call ソケット 要求 言語", "Использование: serve настройки язык | call сокет запрос язык"}, "USAGE_ADMIN": {"Foydalanish: init sozlamalar til | open sozlamalar avlod til", "Usage: init settings locale | open settings generation locale", "使用法: init 設定 言語 | open 設定 世代 言語", "Использование: init настройки язык | open настройки поколение язык"},
}

func Message(code, locale string) string {
	if !ValidLocale(locale) {
		return ""
	}
	i := map[string]int{"uz": 0, "en": 1, "ja": 2, "ru": 3}[locale]
	return catalog[code][i]
}
func socketName(s Settings, g string) string { return filepath.Join(s.SocketRoot, "r1-"+g+".sock") }
func safeDirectory(path string, uid uint32) bool {
	a, e := filepath.Abs(path)
	if e != nil || a != path {
		return false
	}
	resolved, e := filepath.EvalSymlinks(path)
	if e != nil || resolved != path {
		return false
	}
	st, e := os.Lstat(path)
	if e != nil || !st.IsDir() || st.Mode().Perm() != 0700 {
		return false
	}
	v, ok := st.Sys().(*syscall.Stat_t)
	return ok && v.Uid == uid
}
func Serve(ctx context.Context, s Settings, ready func(string)) error {
	if !safeDirectory(s.SocketRoot, s.UID) {
		return inference.ErrDenied
	}
	p, e := NewPilot(s)
	if e != nil {
		return e
	}
	defer p.Close()
	path := socketName(s, p.Generation())
	if len(path) > 103 {
		return inference.ErrInvalid
	}
	if _, e = os.Lstat(path); !os.IsNotExist(e) {
		return inference.ErrDenied
	}
	l, e := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
	if e != nil {
		return inference.ErrUnavailable
	}
	l.SetUnlinkOnClose(false)
	defer l.Close()
	if e = os.Chmod(path, 0600); e != nil {
		return e
	}
	var wg sync.WaitGroup
	defer wg.Wait()
	done := make(chan struct{})
	defer close(done)
	go func() {
		select {
		case <-ctx.Done():
			l.Close()
		case <-done:
		}
	}()
	sem := make(chan struct{}, 4)
	if ready != nil {
		ready(p.Generation())
	}
	for {
		c, e := l.AcceptUnix()
		if e != nil {
			if ctx.Err() != nil {
				return nil
			}
			return inference.ErrUnavailable
		}
		select {
		case sem <- struct{}{}:
		default:
			c.Close()
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			defer c.Close()
			stop := context.AfterFunc(ctx, func() { c.Close() })
			defer stop()
			c.SetDeadline(time.Now().Add(75 * time.Second))
			peer, e := localpeer.Read(c)
			if e != nil || peer.UID != s.UID || peer.GID != s.GID {
				json.NewEncoder(c).Encode(Response{Version: 1, Code: "DENIED"})
				return
			}
			b, e := io.ReadAll(io.LimitReader(c, 16385))
			var out inference.Result
			if e == nil {
				var r Request
				r, e = Decode(b)
				if e == nil {
					out, e = p.Handle(ctx, Account{UID: peer.UID, GID: peer.GID}, r)
				}
			}
			if e != nil {
				out = inference.Result{}
			}
			json.NewEncoder(c).Encode(Response{Version: 1, Code: FailureCode(e), Result: out})
		}()
	}
}
func Call(ctx context.Context, socket, requestPath string) (Response, error) {
	var out Response
	if !filepath.IsAbs(socket) {
		return out, inference.ErrInvalid
	}
	st, e := os.Lstat(socket)
	if e != nil || st.Mode()&os.ModeSocket == 0 || st.Mode().Perm() != 0600 {
		return out, inference.ErrDenied
	}
	v, ok := st.Sys().(*syscall.Stat_t)
	if !ok || v.Uid != uint32(os.Geteuid()) || !safeDirectory(filepath.Dir(socket), uint32(os.Geteuid())) {
		return out, inference.ErrDenied
	}
	f, e := os.Open(requestPath)
	if e != nil {
		return out, inference.ErrInvalid
	}
	b, e := io.ReadAll(io.LimitReader(f, 16385))
	f.Close()
	if e != nil {
		return out, inference.ErrInvalid
	}
	if _, e = Decode(b); e != nil {
		return out, e
	}
	d := net.Dialer{}
	raw, e := d.DialContext(ctx, "unix", socket)
	if e != nil {
		return out, inference.ErrUnavailable
	}
	c := raw.(*net.UnixConn)
	defer c.Close()
	deadline := time.Now().Add(75 * time.Second)
	if v, ok := ctx.Deadline(); ok && v.Before(deadline) {
		deadline = v
	}
	c.SetDeadline(deadline)
	stop := context.AfterFunc(ctx, func() { c.Close() })
	defer stop()
	if _, e = c.Write(b); e != nil {
		return out, inference.ErrUnknown
	}
	c.CloseWrite()
	body, e := io.ReadAll(io.LimitReader(c, 65537))
	if e != nil || len(body) > 65536 || uniqueJSON(body) != nil || json.Unmarshal(body, &out) != nil || out.Version != 1 {
		return Response{}, inference.ErrUnknown
	}
	if _, ok := catalog[out.Code]; !ok {
		return Response{}, inference.ErrUnknown
	}
	return out, nil
}
