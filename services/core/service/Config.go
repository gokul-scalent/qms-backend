package service

type Config struct {
	IsEmailSendingEnabled   string `yaml:"isEmailSendingEnabled"`
	TemplatePath            string `yaml:"templatePath"`
	RaychemLogoLink         string `yaml:"raychemLogoLink"`
	SmtpHost                string `yaml:"smtpHost"`
	SmtpPort                string `yaml:"smtpPort"`
	SmtpEmail               string `yaml:"smtpEmail"`
	SmtpEncryptionType      string `yaml:"smtpEncryptionType"`
	SmtpPassword            string `yaml:"smtpPassword"`
	SmtpUsername            string `yaml:"smtpUsername"`
	SenderEmail             string `yaml:"senderEmail"`
	SenderName              string `yaml:"senderName"`
	DeviationRaisedConstant string `yaml:"deviationRaisedConstant"`
	DeviationEmailSubject   string `yaml:"deviationEmailSubject"`
}

type InvalidFileError struct {
	FileName  string
	ErrorType string
}

type RazorPayConfig struct {
	ApiKey    string `yaml:"apiKey"`
	ApiSecret string `yaml:"apiSecretKey"`
}
