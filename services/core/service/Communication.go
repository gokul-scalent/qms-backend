package service

import (
	"bytes"
	"context"
	"fmt"
	"slices"
	"text/template"

	"github.com/scalent.io/qms-backend/entity"
	"github.com/scalent.io/qms-backend/entity/commonConstants"
	qmsContext "github.com/scalent.io/qms-backend/pkg/context"
	packageEmail "github.com/scalent.io/qms-backend/pkg/email"
	smtp "github.com/scalent.io/qms-backend/pkg/email/smtp"
	"github.com/scalent.io/qms-backend/pkg/errors"
	"github.com/scalent.io/qms-backend/pkg/log"
)

type CommunicationServiceImpl struct {
	config *Config
}

func NewCommunicationServiceImpl(config *Config) (*CommunicationServiceImpl, error) {
	return &CommunicationServiceImpl{
		config: config,
	}, nil
}

func (s *CommunicationServiceImpl) SendEmail(ctx context.Context, toemail string, otp string, otppurpose string, otpExpiryTime int) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>communication: SendEmail started for user id ", reqID)

	type oTPEmail struct {
		OTP             string
		OTPExpiryTime   int
		RaychemLogoLink string
	}

	emailData := oTPEmail{
		OTP:             otp,
		OTPExpiryTime:   otpExpiryTime,
		RaychemLogoLink: s.config.RaychemLogoLink,
	}

	var templatePath string
	var templateConstant string
	var emailSubject string

	tmpl, err := template.ParseFiles(templatePath)
	if err != nil {
		log.Error(err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	var verifyEmailHtmlContent bytes.Buffer

	err = tmpl.ExecuteTemplate(&verifyEmailHtmlContent, fmt.Sprintf("%s.html", templateConstant), emailData)
	if err != nil {
		log.Error(err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)

	}

	emailPayLoad := packageEmail.EmailPayload{
		EmailSubject: emailSubject,
		ToEmail:      toemail,
		HtmlContent:  verifyEmailHtmlContent.String(),
	}

	emailSender := smtp.NewSmtpClient(
		&packageEmail.EmailConfig{
			ServerUrl:      s.config.SmtpHost,
			Port:           s.config.SmtpPort,
			AccessKey:      s.config.SmtpUsername,
			SecretKey:      s.config.SmtpPassword,
			EncryptionType: s.config.SmtpEncryptionType,
		})

	emailPayLoad.SenderEmail = s.config.SenderEmail
	emailPayLoad.SenderName = s.config.SenderName

	_, err = emailSender.Send(ctx, emailPayLoad, "")
	if err != nil {
		log.Error(err.Error(), reqID)
	}

	log.Info("core>service>communication: SendEmail completed for user id ", reqID)
	return nil
}

func (s *CommunicationServiceImpl) SendNotification(ctx context.Context, notificationPurpose string, user entity.User) errors.Response {
	reqID, _ := qmsContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>communication: SendEmail started for user id ", reqID)

	type WelcomeEmailData struct {
		UserName        string
		RoleName        string
		LoginEmail      string
		LoginPassword   string
		RaychemLogoLink string
	}

	emailData := WelcomeEmailData{
		UserName: user.FirstName + " " + user.LastName,
		// RoleName:        user.Role,
		LoginEmail:      user.Email,
		LoginPassword:   user.Password,
		RaychemLogoLink: s.config.RaychemLogoLink,
	}

	var templatePath string
	var templateConstant string
	var emailSubject string

	switch {
	case notificationPurpose == commonConstants.DEVIATION_REQUEST_REVIEW_NOTIFICATION &&
		slices.ContainsFunc(user.Role, func(role entity.Role) bool {
			return role.Code == commonConstants.ROLE_CODE_CFT
		}):

		templatePath = fmt.Sprintf(s.config.TemplatePath, s.config.DeviationRaisedConstant)
		templateConstant = s.config.DeviationRaisedConstant
		emailSubject = s.config.DeviationEmailSubject
	}

	tmpl, err := template.ParseFiles(templatePath)
	if err != nil {
		log.Error(err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)
	}

	var verifyEmailHtmlContent bytes.Buffer

	err = tmpl.ExecuteTemplate(&verifyEmailHtmlContent, fmt.Sprintf("%s.html", templateConstant), emailData)
	if err != nil {
		log.Error(err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.INTERNAL_SERVER_ERROR)

	}

	emailPayLoad := packageEmail.EmailPayload{
		EmailSubject: emailSubject,
		ToEmail:      user.Email,
		HtmlContent:  verifyEmailHtmlContent.String(),
	}

	emailSender := smtp.NewSmtpClient(
		&packageEmail.EmailConfig{
			ServerUrl:      s.config.SmtpHost,
			Port:           s.config.SmtpPort,
			AccessKey:      s.config.SmtpUsername,
			SecretKey:      s.config.SmtpPassword,
			EncryptionType: s.config.SmtpEncryptionType,
		})

	emailPayLoad.SenderEmail = s.config.SenderEmail
	emailPayLoad.SenderName = s.config.SenderName

	_, err = emailSender.Send(ctx, emailPayLoad, "")
	if err != nil {
		log.Error(err.Error(), reqID)
	}

	log.Info("core>service>communication: Send Notification completed ", reqID)
	return nil
}
