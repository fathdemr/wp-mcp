package WPServices

import (
	"os"
	"os/signal"
	"syscall"
)

func (s *WPServices) WaitForShutdown() {
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	<-c

	s.Client.Disconnect()
}
