package domain

type User struct {
	ID          UserID
	DisplayName *DisplayName
	Bio         Bio
	AvatarURL   *string
	Version     int64
}
