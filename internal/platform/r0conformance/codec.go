// Package r0conformance implements synthetic protocol conformance only, not Run admission.
package r0conformance

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"unicode"
	"unicode/utf8"
)

var ErrFormat = errors.New("r0conformance: invalid encoding")

const Purpose = "record-created-only"
const Custody = "local-db+host-witness-v1"

type ID [32]byte
type Intent struct{ Project, Instance, Configuration, Task, Assignment string }
type encoder struct {
	bytes.Buffer
	err error
}

func (e *encoder) lp(s string) {
	if len(s) > 65535 {
		e.err = ErrFormat
		return
	}
	e.u16(uint16(len(s)))
	e.WriteString(s)
}
func (e *encoder) u16(v uint16) { var b [2]byte; binary.BigEndian.PutUint16(b[:], v); e.Write(b[:]) }
func (e *encoder) u32(v uint32) { var b [4]byte; binary.BigEndian.PutUint32(b[:], v); e.Write(b[:]) }
func (e *encoder) u64(v uint64) { var b [8]byte; binary.BigEndian.PutUint64(b[:], v); e.Write(b[:]) }
func validID(s string) bool {
	if len(s) == 0 || len(s) > 256 || !utf8.ValidString(s) {
		return false
	}
	r := []rune(s)
	if unicode.IsSpace(r[0]) || unicode.IsSpace(r[len(r)-1]) {
		return false
	}
	for _, c := range r {
		if unicode.IsControl(c) {
			return false
		}
	}
	return true
}
func validRef(s string) bool {
	if len(s) == 0 || len(s) > 256 {
		return false
	}
	for _, c := range s {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || bytes.ContainsRune([]byte("-_.:/@"), c)) {
			return false
		}
	}
	return true
}
func EncodeIntent(i Intent) ([]byte, error) {
	if !validID(i.Project) || !validID(i.Instance) || !validID(i.Task) || !validRef(i.Configuration) || !validRef(i.Assignment) {
		return nil, ErrFormat
	}
	e := encoder{}
	e.WriteString("NXRI0001")
	e.u16(6)
	for _, s := range []string{Purpose, i.Project, i.Instance, i.Configuration, i.Task, i.Assignment} {
		e.lp(s)
	}
	if e.err != nil || e.Len() > 8192 {
		return nil, ErrFormat
	}
	return e.Bytes(), nil
}

type decoder struct {
	b   []byte
	off int
	err error
}

func (d *decoder) take(n int) []byte {
	if n < 0 || n > len(d.b)-d.off {
		d.err = ErrFormat
		return nil
	}
	b := d.b[d.off : d.off+n]
	d.off += n
	return b
}
func (d *decoder) u16() uint16 {
	b := d.take(2)
	if b == nil {
		return 0
	}
	return binary.BigEndian.Uint16(b)
}
func (d *decoder) lp() string { return string(d.take(int(d.u16()))) }
func DecodeIntent(b []byte) (Intent, error) {
	var z Intent
	if len(b) > 8192 {
		return z, ErrFormat
	}
	d := decoder{b: b}
	if string(d.take(8)) != "NXRI0001" || d.u16() != 6 || d.lp() != Purpose {
		return z, ErrFormat
	}
	i := Intent{d.lp(), d.lp(), d.lp(), d.lp(), d.lp()}
	if d.err != nil || d.off != len(b) {
		return z, ErrFormat
	}
	encoded, e := EncodeIntent(i)
	if e != nil || !bytes.Equal(b, encoded) {
		return z, ErrFormat
	}
	return i, nil
}
func Namespace(tenant, producer string) ([]byte, error) {
	if !validID(tenant) || !validID(producer) {
		return nil, ErrFormat
	}
	e := encoder{}
	e.WriteString("NXNS0001")
	e.u16(3)
	e.lp(Purpose)
	e.lp(tenant)
	e.lp(producer)
	return e.Bytes(), e.err
}
func validNamespace(b []byte) bool {
	d := decoder{b: b}
	if string(d.take(8)) != "NXNS0001" || d.u16() != 3 || d.lp() != Purpose {
		return false
	}
	a, c := d.lp(), d.lp()
	expected, e := Namespace(a, c)
	return d.err == nil && d.off == len(b) && e == nil && bytes.Equal(expected, b)
}

// MaterialEqual deliberately compares full bytes even if hashes match.
func MaterialEqual(a, b []byte) bool { return bytes.Equal(a, b) }

type Attribution struct {
	UID, GID                                             uint32
	Operator, Workload, Organization, Tenant, Project    string
	IdentityRevision, MembershipRevision, TenantRevision uint64
	Policy                                               string
	PolicyRevision                                       uint64
	Intent                                               Intent
	Generation                                           ID
}

func EncodeAttribution(a Attribution) ([]byte, error) {
	if a.Generation == (ID{}) || a.Project != a.Intent.Project {
		return nil, ErrFormat
	}
	if _, e := EncodeIntent(a.Intent); e != nil {
		return nil, e
	}
	e := encoder{}
	e.WriteString("NXAT0001")
	e.u32(a.UID)
	e.u32(a.GID)
	for _, s := range []string{a.Operator, a.Workload, a.Organization, a.Tenant, a.Project} {
		if !validID(s) {
			return nil, ErrFormat
		}
		e.lp(s)
	}
	for _, r := range []uint64{a.IdentityRevision, a.MembershipRevision, a.TenantRevision} {
		if r == 0 || r > 9223372036854775807 {
			return nil, ErrFormat
		}
		e.u64(r)
	}
	if !validID(a.Policy) || a.PolicyRevision == 0 || a.PolicyRevision > 9223372036854775807 {
		return nil, ErrFormat
	}
	e.lp(a.Policy)
	e.u64(a.PolicyRevision)
	for _, s := range []string{a.Intent.Instance, a.Intent.Configuration, a.Intent.Task, a.Intent.Assignment, "kernel-account+owner-binding", "not-required-by-exact-policy", Custody} {
		e.lp(s)
	}
	e.Write(a.Generation[:])
	if e.Len() > 8192 {
		return nil, ErrFormat
	}
	return e.Bytes(), e.err
}

type Receipt struct {
	Event, Token, Run, Generation, Prepare                           ID
	Namespace                                                        []byte
	Disposition                                                      byte
	Intent, Projection                                               []byte
	Decision, Policy                                                 string
	PolicyRevision, PrepareSequence, OccurredMicros, PersistedMicros uint64
}

func EncodeReceipt(r Receipt) ([]byte, error) {
	if r.Event == (ID{}) || r.Token == (ID{}) || r.Generation == (ID{}) || r.Prepare == (ID{}) || r.PrepareSequence == 0 || !validNamespace(r.Namespace) || !validID(r.Policy) || (r.Disposition == 1 && r.Decision != "created") || (r.Disposition == 2 && r.Decision != "source-ineligible") || r.PolicyRevision == 0 || r.PolicyRevision > 9223372036854775807 {
		return nil, ErrFormat
	}
	if _, e := DecodeIntent(r.Intent); e != nil {
		return nil, e
	}
	if r.Disposition != 1 && r.Disposition != 2 {
		return nil, ErrFormat
	}
	if r.Disposition == 1 && (r.Run == (ID{}) || len(r.Projection) == 0) || r.Disposition == 2 && (r.Run != (ID{}) || len(r.Projection) != 0) {
		return nil, ErrFormat
	}
	if len(r.Projection) > 8192 {
		return nil, ErrFormat
	}
	e := encoder{}
	e.WriteString("NXEV0001")
	e.Write(r.Event[:])
	e.lp(string(r.Namespace))
	e.Write(r.Token[:])
	e.WriteByte(r.Disposition)
	if r.Disposition == 1 {
		e.WriteByte(1)
		e.Write(r.Run[:])
	} else {
		e.WriteByte(0)
	}
	h := sha256.Sum256(r.Intent)
	e.Write(h[:])
	h = ID{}
	if r.Disposition == 1 {
		h = sha256.Sum256(r.Projection)
	}
	e.Write(h[:])
	e.lp(r.Decision)
	e.lp(r.Policy)
	e.u64(r.PolicyRevision)
	e.Write(r.Generation[:])
	e.u64(r.PrepareSequence)
	e.Write(r.Prepare[:])
	e.lp(Custody)
	e.u64(r.OccurredMicros)
	e.u64(r.PersistedMicros)
	e.lp("local-primary+coordinator-observation")
	if e.Len() > 8192 {
		return nil, ErrFormat
	}
	return e.Bytes(), e.err
}

func (d *decoder) u8() byte {
	b := d.take(1)
	if b == nil {
		return 0
	}
	return b[0]
}
func (d *decoder) u32() uint32 {
	b := d.take(4)
	if b == nil {
		return 0
	}
	return binary.BigEndian.Uint32(b)
}
func (d *decoder) u64() uint64 {
	b := d.take(8)
	if b == nil {
		return 0
	}
	return binary.BigEndian.Uint64(b)
}
func (d *decoder) id() ID { var a ID; copy(a[:], d.take(32)); return a }
func DecodeAttribution(b []byte) (Attribution, error) {
	var z Attribution
	if len(b) > 8192 {
		return z, ErrFormat
	}
	d := decoder{b: b}
	if string(d.take(8)) != "NXAT0001" {
		return z, ErrFormat
	}
	a := Attribution{UID: d.u32(), GID: d.u32(), Operator: d.lp(), Workload: d.lp(), Organization: d.lp(), Tenant: d.lp(), Project: d.lp(), IdentityRevision: d.u64(), MembershipRevision: d.u64(), TenantRevision: d.u64(), Policy: d.lp(), PolicyRevision: d.u64()}
	a.Intent = Intent{a.Project, d.lp(), d.lp(), d.lp(), d.lp()}
	if d.lp() != "kernel-account+owner-binding" || d.lp() != "not-required-by-exact-policy" || d.lp() != Custody {
		return z, ErrFormat
	}
	a.Generation = d.id()
	encoded, e := EncodeAttribution(a)
	if d.err != nil || d.off != len(b) || e != nil || !bytes.Equal(b, encoded) {
		return z, ErrFormat
	}
	return a, nil
}
func DecodeReceipt(b, intent, projection []byte) (Receipt, error) {
	var z Receipt
	if len(b) > 8192 {
		return z, ErrFormat
	}
	d := decoder{b: b}
	if string(d.take(8)) != "NXEV0001" {
		return z, ErrFormat
	}
	r := Receipt{Event: d.id(), Namespace: []byte(d.lp()), Token: d.id(), Disposition: d.u8()}
	present := d.u8()
	if present == 1 {
		r.Run = d.id()
	} else if present != 0 {
		return z, ErrFormat
	}
	intentHash, projectionHash := d.id(), d.id()
	if intentHash != sha256.Sum256(intent) {
		return z, ErrFormat
	}
	var expected ID
	if len(projection) > 0 {
		expected = sha256.Sum256(projection)
	}
	if projectionHash != expected {
		return z, ErrFormat
	}
	r.Intent = intent
	r.Projection = projection
	r.Decision = d.lp()
	r.Policy = d.lp()
	r.PolicyRevision = d.u64()
	r.Generation = d.id()
	r.PrepareSequence = d.u64()
	r.Prepare = d.id()
	if d.lp() != Custody {
		return z, ErrFormat
	}
	r.OccurredMicros = d.u64()
	r.PersistedMicros = d.u64()
	if d.lp() != "local-primary+coordinator-observation" {
		return z, ErrFormat
	}
	encoded, e := EncodeReceipt(r)
	if d.err != nil || d.off != len(b) || e != nil || !bytes.Equal(encoded, b) {
		return z, ErrFormat
	}
	return r, nil
}
