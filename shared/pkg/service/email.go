package service

import (
	"context"
	"fmt"

	"aft/shared/pkg/domain"
)

const (
	passwordResetSubject = "Start AFT. Создайте пароль безопасности"
	passwordResetMessage = `Создайте пароль безопасности<br><br>
%s, здравствуйте!<br>
Вы получили это письмо, потому что вы были добавлены администратором системы Start AFT или был отправлен запрос на сброс пароля для вашей учетной записи.<br>
Нажмите на следующую ссылку или скопируйте её в адресную строку вашего браузера: ссылка для сброса пароля.<br><br>
1) Нажмите на следующую ссылку или скопируйте её в адресную строку вашего браузера: <a href="%s">ссылка для сброса пароля</a>.<br>
2) Введите пароль и подтвердите его.<br>
3) Нажмите кнопку "Сохранить".<br><br>
Start AFT`
)

type emailService struct {
	frontBaseUrl           string
	smtpAdapter            domain.SmtpAdapter
	userCredentialsStorage domain.UserCredentialsStorage
}

func NewEmailService(frontBaseUrl string, smtpAdapter domain.SmtpAdapter) domain.EmailService {
	return &emailService{frontBaseUrl: frontBaseUrl, smtpAdapter: smtpAdapter}
}

func (s *emailService) SendPasswordResetMessage(ctx context.Context, credentials *domain.UserCredentials) error {
	if credentials.Email == "" {
		return fmt.Errorf(
			"%w: %s #%s",
			domain.ErrUserNoEmail,
			credentials.Username,
			credentials.UserId.String(),
		)
	}

	resetUrl := fmt.Sprintf("%s/registration?token=%s", s.frontBaseUrl, credentials.OneTimeToken)
	resetMessage := fmt.Sprintf(passwordResetMessage, credentials.Username, resetUrl)

	return s.smtpAdapter.SendMessage(ctx, credentials.Email, passwordResetSubject, resetMessage)
}
