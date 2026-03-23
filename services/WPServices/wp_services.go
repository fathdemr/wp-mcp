package WPServices

import (
	"fmt"

	"github.com/spf13/viper"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/types/events"
	"gorm.io/gorm"
)

type WPServices struct {
	DB      *gorm.DB
	Params  *viper.Viper
	Client  *whatsmeow.Client
	handler MessageHandler
}

func New(db *gorm.DB, params *viper.Viper) (service *WPServices) {
	return &WPServices{
		DB:     db,
		Params: params,
		Client: nil,
	}
}

func (s *WPServices) GetDSN() string {
	// Postgres DB Initializing
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		s.Params.GetString("db.live.host"),
		s.Params.GetString("db.live.port"),
		s.Params.GetString("db.live.user_name"),
		s.Params.GetString("db.live.password"),
		s.Params.GetString("db.live.db_name"),
	)

	if s.Params.GetString("environment") == "test" {
		dsn = fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
			s.Params.GetString("db.test.host"),
			s.Params.GetString("db.test.port"),
			s.Params.GetString("db.test.user_name"),
			s.Params.GetString("db.test.password"),
			s.Params.GetString("db.test.db_name"),
		)
		return dsn
	}
	return dsn
}

func (s *WPServices) UseClient(client *whatsmeow.Client) {
	s.Client = client
}

func (s *WPServices) defaultHandler(evt interface{}) {
	switch v := evt.(type) {
	case *events.Message:
		//TODO bu kısımda worker pool kullanarak daha güvenli yapılabilir.
		go s.handleMessage(v) // Goroutine ile async işle
	}
}

type MessageHandler func(msg string, from string)

func (s *WPServices) handleMessage(evt *events.Message) {

	msg := evt.Message.GetConversation()
	from := evt.Info.Sender.String()

	// Boş mesaj kontrolü
	if msg == "" {
		return
	}

	if s.handler != nil {
		s.handler(msg, from)
	}
}
