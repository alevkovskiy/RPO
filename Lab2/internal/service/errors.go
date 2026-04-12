package service

import "errors"

var (
	// ErrUnauthorized возвращается при ошибке входа или неверном JWT.
	ErrUnauthorized = errors.New("требуется авторизация")
	// ErrForbidden возвращается, когда пользователь не имеет нужных прав.
	ErrForbidden = errors.New("недостаточно прав")
	// ErrNotFound возвращается, когда сущность не найдена.
	ErrNotFound = errors.New("объект не найден")
	// ErrValidation возвращается при некорректных входных данных.
	ErrValidation = errors.New("ошибка валидации")
)
