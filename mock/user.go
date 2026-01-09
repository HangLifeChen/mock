//go:generate mockgen -source=user.go -destination=mock_user.go -package mock

package mock

import "errors"

type IUser interface {
	Get(id string) (User, error)
}
type User struct {
	Username string
	Password string
}

var (
	ErrEmptyID     = errors.New("empty id")
	ErrUserNotFond = errors.New("user not found") // 修正拼写错误
)

func QueryUser(db IUser, id string) (User, error) {
	if id == "" {
		return User{}, ErrEmptyID
	}
	return db.Get(id)
}

//# 语法： mockgen [-flag] path interface
// mockgen -source=user.go -destination=mock_user.go -package mock i-go/test/mock IUser
//go generate ./...
