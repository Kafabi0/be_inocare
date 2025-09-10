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

r.GET("/pasien", controllers.GetAllPasien)
r.GET("/pasien/:id", controllers.GetPasienByID)
r.POST("/pasien", controllers.CreatePasien)
r.PUT("/pasien/:id", controllers.UpdatePasien)
r.DELETE("/pasien/:id", controllers.DeletePasien)

r.POST("/transaksi", controllers.CreateTransaksi)
r.GET("/transaksi", controllers.GetTransaksi)

// Chart global
r.GET("/chart/bar", controllers.GetBarChartAll)
r.GET("/chart/pie", controllers.GetPieChartPerBulan)

// Chart per pasien
r.GET("/pasien/:id/chart", controllers.GetChartTransaksiPasien)
r.GET("/pasien/:id/pie", controllers.GetPieTransaksiPasien)
r.Static("/uploads", "./uploads")

}
