package routes

import (
	"BE2/controllers"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
    r.POST("/contact", controllers.SubmitContact)
    r.GET("/feedbacks", controllers.GetFeedbacks)
    r.POST("/patients/register", controllers.RegisterPatient)
    r.GET("/patients", controllers.GetPatients)
    r.PUT("/patients/verify/:id", controllers.VerifyPatient)
    r.GET("/patients/:id", controllers.GetPatientStatus)      // pasien cek status

    r.POST("/register", controllers.RegisterUser)
r.POST("/login", controllers.LoginUser)
}
