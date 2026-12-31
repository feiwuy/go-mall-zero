package utils

import "golang.org/x/crypto/bcrypt"

func HashPwd(pwd string) ([]byte, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(pwd), bcrypt.DefaultCost)
	return hashed, err
}

func CheckPwd(input, HashPwd string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(HashPwd), []byte(input))
	return err == nil
}
