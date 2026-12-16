package user_account

import "golang.org/x/crypto/bcrypt"

// hashPassword 对明文密码进行哈希加密（注册、重置密码时调用）
func hashPassword(password string) (string, error) {
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashedBytes), nil
}

// checkPassword 校验明文密码与数据库里的哈希密文是否匹配（登录时调用）
func checkPassword(hashedPassword, plainPassword string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(plainPassword))
	return err == nil
}
