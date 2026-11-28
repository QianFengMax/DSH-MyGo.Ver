package shell

import (
	"errors"
	"fmt"
	"strings"
)

func OpenUsing(target string, native, fallback func(string) error) error {
	if strings.TrimSpace(target) == "" || strings.ContainsRune(target, 0) {
		return errors.New("无法打开空地址或包含空字符的地址")
	}
	nativeErr := tryExternalOpen(native, target)
	if nativeErr == nil {
		return nil
	}
	if fallbackErr := tryExternalOpen(fallback, target); fallbackErr != nil {
		return fmt.Errorf("无法打开系统默认应用：%w", errors.Join(
			fmt.Errorf("native: %w", nativeErr),
			fmt.Errorf("fallback: %w", fallbackErr),
		))
	}
	return nil
}

func tryExternalOpen(open func(string) error, target string) (err error) {
	defer func() {
		if failure := recover(); failure != nil {
			err = fmt.Errorf("external opener panicked: %v", failure)
		}
	}()
	return open(target)
}
