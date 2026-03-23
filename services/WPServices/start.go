package WPServices

import (
	"context"
	"fmt"
	"os"

	_ "github.com/lib/pq"
	"github.com/mdp/qrterminal"
)

func (s *WPServices) Start() error {

	s.Client.AddEventHandler(s.defaultHandler)

	if s.Client.Store.ID == nil {
		qrChan, err := s.Client.GetQRChannel(context.Background())

		if err != nil {
			return err
		}

		go func() {
			for evt := range qrChan {
				switch evt.Event {
				case "code":
					fmt.Println("QR:")
					qrterminal.GenerateHalfBlock(evt.Code, qrterminal.M, os.Stdout)
				case "success":
					fmt.Println("Login successful")
				case "timeout":
					fmt.Println("QR timeout")
				}
			}
		}()

		if err := s.Client.Connect(); err != nil {
			return err
		}
	} else {
		if err := s.Client.Connect(); err != nil {
			return err
		}
	}

	return nil
}
