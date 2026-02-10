package config

import "os"

type Config struct {
	BaseURL struct {
		L1 struct {
			TelegramUserbot  string
			TelegramBot      string
			TelegramNotifier string
			WhatsApp         string
			WhatsAppSlave    string
			Widget           string
			Masf             string
			EmailSender      string
			Waba             string
			CRMBridge        string
		}
		L2 struct {
			User              string
			Text              string
			Model             string
			Scheduler         string
			Integrations      string
			Audio             string
			Funnel            string
			BitrixLeadService string
		}
		L3 struct {
			Text  string
			Audio string
			Meta  string
		}
		L4 struct {
			Backend   string
			Scheduler string
		}
	}
	Debug bool
}

func NewConfig() *Config {
	return &Config{}
}

func (cfg *Config) Init() error {
	_, cfg.Debug = os.LookupEnv("DEBUG")

	cfg.BaseURL.L1.TelegramBot = "http://telegram-master.telegram-master.svc.cluster.local:8080"
	cfg.BaseURL.L1.TelegramUserbot = "https://ident.me"
	cfg.BaseURL.L1.TelegramNotifier = "http://telegram-lead-notifier.telegram-lead-notifier.svc.cluster.local:8080"
	cfg.BaseURL.L1.WhatsApp = "http://whatsapp-master-test.whatsapp-master-test.svc.cluster.local:9876"
	cfg.BaseURL.L1.WhatsAppSlave = "http://whatsapp-slave-test.whatsapp-slave-test.svc.cluster.local:9876"
	cfg.BaseURL.L1.EmailSender = "http://email-sender.email-sender.svc.cluster.local:8080"
	cfg.BaseURL.L1.Waba = "http://asdfgqwefqsdfadf.website:7653"

	cfg.BaseURL.L2.User = "http://user-operator.user-operator.svc.cluster.local:8080"
	cfg.BaseURL.L2.Funnel = "http://funnel-operator.funnel-operator.svc.cluster.local:8080"
	cfg.BaseURL.L2.Text = "http://text-operator.text-operator.svc.cluster.local:8080"
	cfg.BaseURL.L2.Model = "http://model-operator.model-operator.svc.cluster.local:8080"
	cfg.BaseURL.L2.Scheduler = "http://scheduler-operator.scheduler-operator.svc.cluster.local:8089"
	cfg.BaseURL.L2.Audio = "http://audio-operator.audio-operator.svc.cluster.local:8087"
	cfg.BaseURL.L2.Integrations = "http://localhost:8080"

	cfg.BaseURL.L3.Text = "http://text-core.text-core.svc.cluster.local:8086"
	cfg.BaseURL.L3.Audio = "http://tapi.tapi.svc.cluster.local:9846"

	if cfg.Debug {
		cfg.BaseURL.L1.WhatsApp = "http://localhost:9875"
		cfg.BaseURL.L1.WhatsAppSlave = "http://localhost:9876"
		cfg.BaseURL.L1.TelegramNotifier = "http://localhost:9080"
		cfg.BaseURL.L1.Waba = "http://localhost:7653"
		cfg.BaseURL.L1.TelegramBot = "http://localhost:8090"
		cfg.BaseURL.L1.EmailSender = "http://localhost:8070"
		cfg.BaseURL.L1.CRMBridge = "http://localhost:9875"

		cfg.BaseURL.L2.Funnel = "http://localhost:8081"
		cfg.BaseURL.L2.Scheduler = "http://localhost:8082"
		cfg.BaseURL.L2.User = "http://localhost:8083"
		cfg.BaseURL.L2.Integrations = "http://localhost:8084"
		cfg.BaseURL.L2.Text = "http://localhost:8085"

		cfg.BaseURL.L3.Text = "http://localhost:8180"
	}

	return nil
}
