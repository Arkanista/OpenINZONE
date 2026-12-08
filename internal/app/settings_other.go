//go:build !linux

package app

func isAutostartEnabled() bool {
	return false
}

func setAutostartEnabled(_ bool) error {
	return nil
}

// SendDesktopNotification is handled via desktop notifications on Linux.
func (s *Service) SendDesktopNotification(_ string, _ string) error {
	return nil
}

// OpenExternalURL opens a URL on supported desktop platforms.
func (s *Service) OpenExternalURL(_ string) error {
	return nil
}
