package models

import (
	"errors"

	"example.com/pro_ject/api_test/db"
	"example.com/pro_ject/models/utils"
)

type User struct {
	ID int64 `json:"id"`

	Email string  `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`

}

func (u *User) Save() error {
	query := " INSERT INTO user (email, password) VALUES(?,?)"
	stmt, err := db.DB.Prepare(query)

	if err != nil{
		return err
	}
	defer stmt.Close()

   hashedPasword, err := utils.Hashpassword(u.Password)
   if  err != nil{
	return err
   }
	result , err := stmt.Exec(u.Email, hashedPasword)
	if err != nil {
		return err 
	}
	userid, err := result.LastInsertId()

	u.ID = userid
	return err
}

func (u User) ValidateCredentials() error{
	query := "SELECT email, password FROM user WHERE email=?"
	row := db.DB.QueryRow(query, u.Email)
	
	
	var retrievedpassword string
	err := row.Scan(&u.ID,&retrievedpassword)

	if err != nil {
		return errors.New("crendentials invalid")
	}
  passwordisvalid := utils.CheckpasswordHash(u.Password, retrievedpassword)

  if !passwordisvalid {
	return  errors.New("credentials invalid")
  }
  
  return nil

}