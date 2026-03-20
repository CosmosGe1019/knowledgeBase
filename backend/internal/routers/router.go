package router

import (
	"net/http"
	"rustpbx-backend/docs"
	"rustpbx-backend/internal/controller"
	"rustpbx-backend/internal/middleware"
	"rustpbx-backend/pkg/log"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.uber.org/zap"
)

func NewRouter() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)

	server := gin.Default()
	server.Use(Cors())
	server.Use(Recovery)

	docs.SwaggerInfo.BasePath = "/"
	server.GET("/docs/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	server.Static("/assets", "./static/dist/assets")
	server.GET("/", func(c *gin.Context) {
		c.File("./static/dist/index.html")
	})

	// 认证相关路由（不需要认证中间件）
	authController := controller.NewAuthController()

	group := server.Group("/api")
	{
		// 需要认证的路由组
		protectedGroup := group.Group("")
		protectedGroup.Use(middleware.AuthMiddleware())
		{
			protectedGroup.GET("/socket.io", controller.RunSocket)
			protectedGroup.GET("/rustpbx/ice-url", controller.GetIceUrl)
			protectedGroup.POST("/search", controller.SearchHandler)

			// 用户相关
			authGroup := protectedGroup.Group("/auth")
			{
				authGroup.POST("/logout", authController.Logout)
				authGroup.GET("/profile", authController.Profile)
				authGroup.PUT("/change-password", authController.ChangePassword)
				authGroup.GET("/verify", authController.VerifyLogin)
			}

			// ai设定相关
			AISetting := protectedGroup.Group("/ai-settings")
			{
				AISetting.POST("/add", controller.CreateAISettingHandler)
				AISetting.GET("/list", controller.ListAISettingsHandler)
				AISetting.PUT("/update", controller.UpdateAISettingHandler)
				AISetting.DELETE("/delete/:uuid", controller.DeleteAISettingHandler)
				AISetting.GET("/view/:uuid", controller.SingleAISettingHandler)
			}

			Conversation := protectedGroup.Group("/conversation")
			{
				Conversation.GET("/list", controller.ListHistoryConversations)
				Conversation.GET("/messages/:uuid", controller.GetMessagesByConversation)
				Conversation.DELETE("/delete/:uuid", controller.DeleteConversation)
				Conversation.PUT("/update", controller.UpdateConversation)
			}

			// Pinecone 相关路由
			Pinecone := protectedGroup.Group("/pinecone")
			{
				Pinecone.POST("/file/upload", controller.UploadAndVectorize)
				Pinecone.POST("/file/list", controller.ListFilesByNamespace)
				Pinecone.DELETE("/file/delete", controller.DeleteFileByUuid)
				Pinecone.POST("/namespace/create", controller.CreateNamespace)
				Pinecone.PUT("/namespace/update", controller.UpdateNamespace)
				Pinecone.DELETE("/namespace/delete/:uuid", controller.DeleteNamespace)
				Pinecone.GET("/namespace/list", controller.ListNamespace)
			}
		}

		// 不需要认证的路由
		unProtectedGroup := group.Group("")
		{
			unProtectedGroup.GET("/test", controller.TestApi)

			authGroup := unProtectedGroup.Group("/auth")
			{
				authGroup.POST("/login", authController.Login)
				authGroup.POST("/register", authController.Register)
				authGroup.GET("/send/:email", authController.SendCode)
			}
		}

	}
	return server
}

func Cors() gin.HandlerFunc {
	return func(c *gin.Context) {
		method := c.Request.Method
		origin := c.Request.Header.Get("Origin") //请求头部
		if origin != "" {
			c.Header("Access-Control-Allow-Origin", origin) // 可将将 * 替换为指定的域名
			c.Header("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE, UPDATE")
			c.Header("Access-Control-Allow-Headers", "Origin, X-Requested-With, Content-Type, Accept, Authorization")
			c.Header("Access-Control-Expose-Headers", "Content-Length, Access-Control-Allow-Origin, Access-Control-Allow-Headers, Cache-Control, Content-Language, Content-Type")
			c.Header("Access-Control-Allow-Credentials", "true")
			c.Header("Vary", "Origin")
		}
		//允许类型校验
		if method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		defer func() {
			if err := recover(); err != nil {
				log.Logger.Error("HttpError", zap.Any("HttpError", err))
			}
		}()

		c.Next()
	}
}

func Recovery(c *gin.Context) {
	defer func() {
		if r := recover(); r != nil {
			log.Logger.Error("gin catch error: ", log.Any("gin catch error: ", r))
			c.JSON(http.StatusInternalServerError, nil)
		}
	}()
	c.Next()
}
