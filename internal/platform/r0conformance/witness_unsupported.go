//go:build !darwin || !arm64

package r0conformance

import "os"

func openJournal(string, bool) (*os.File, error) { return nil, ErrContinuity }
func syncDirectory(string) error                 { return ErrContinuity }
