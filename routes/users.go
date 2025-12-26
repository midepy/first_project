package routes

import (
	"net/http"

	"example.com/pro_ject/models"
	"example.com/pro_ject/models/utils"
	"github.com/gin-gonic/gin"
)

func signup(context *gin.Context){
	var user models.User

	err := context.ShouldBindJSON(&user)

    if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message":" could not parse request data."})
		return
	}

	err = user.Save()

	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "Could not save user."})
	}
	context.JSON(http.StatusCreated, gin.H{"message": "user created successfully"})
}

func login(context *gin.Context){

	var user models.User

	err := context.ShouldBindJSON(&user)

	if err != nil{
		context.JSON(http.StatusBadRequest, gin.H{"message":"could not parse request data."})
		return
	}
   err = user.ValidateCredentials()

   token, err :=utils.GenerateToken(user.Email, user.ID)

   if err != nil{
	context.JSON(http.StatusUnauthorized, gin.H{"message": "could not authenticate user ." })
	return 
   }

  context.JSON(http.StatusOK, gin.H{"message": "login successful", "token": token})

}