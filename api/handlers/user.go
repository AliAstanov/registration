package handlers

import (
	"registration/models"
	"registration/pkg/db/utils"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

//bind reqbody
//check user exists

func (h *handler) CheckUserExists(c *gin.Context) {
	ctx := c.Request.Context()
	var reqBody models.CheckUser

	if err := c.BindJSON(&reqBody); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed bind data"})
		log.Printf("Failed bind json data: %v", err)
	}

	exists, err := h.storage.GetUser().CheckUserExists(ctx, &reqBody)
	if err != nil {
		log.Println("CheckUserExists query failed:", err)
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Failed to check user"})
		return
	}
	if !exists {
		c.JSON(http.StatusOK, models.CheckExistsResp{
			Exists: exists,
			Status: "login",
		})

	} else {
		c.JSON(http.StatusOK, models.CheckExistsResp{
			Exists: exists,
			Status: "register",
		})
	}
}

// bind req body
// generate otp
// send otp and user data to cache
// send otp to mail
func (h *handler) SignUp(c *gin.Context) {
	var reqBody models.SignUp
	ctx := c.Request.Context()

	if err := c.Bind(&reqBody); err != nil {
		c.JSON(400, "Failed bind request body")
		log.Println("Failed bind request body:", err)
		return
	}

	otp, _ := utils.GenerateOTP(6)

	err := h.storage.GetRedis().Set(ctx, otp, reqBody, int(time.Minute)*3)
	if err != nil {
		log.Println("Failed to Set request body on signup:", err)
		return
	}

	if err = utils.SendMail([]string{reqBody.Gmail}, otp); err != nil {
		log.Println("Failed send msg to email:", err)
		return
	}

	c.JSON(201, "we are send otp code! to "+reqBody.Gmail)

}

// bind req body
func (h *handler) CheckOtp(c *gin.Context) {
	ctx := c.Request.Context()
	var reqBody models.CheckOtp

	if err := c.Bind(&reqBody); err != nil {
		c.JSON(400, gin.H{"error": "Invalid request body"})
		log.Println("Invalid request body:", err)
		return
	}

	data, err := h.storage.GetRedis().Get(ctx, reqBody.Gmail, reqBody.Otp)
	if err != nil {
		log.Println("error on check otp:", err)
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(data.Password),10)
		if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to hash password"})
		log.Println("Failed to hash password:", err)
		return
	}
	data.Password = string(hash)
	
	err = h.storage.GetUser().CreateUser(c.Request.Context(), data)

	if err != nil {
		c.JSON(500, gin.H{"error": "Failed create user"})
		log.Println("error on create user:", err)
		return
	}
	c.JSON(201, gin.H{"message": "you are soccessfully registed"})

}
