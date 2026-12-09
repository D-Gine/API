/*
** D&GINE Project, 2026
** API
** File description:
** main.go
 */

package main

import (
	"api/src/controllers/account"
	"api/src/controllers/auth"
	"api/src/controllers/characters"
	"api/src/controllers/components"
	"api/src/controllers/enums"

	"api/src/controllers/dev"
	"api/src/controllers/fileserver"
	"api/src/controllers/nodes"
	"api/src/controllers/rulesets"
	"api/src/controllers/types"
	"api/src/controllers/users"
	"api/src/database"
	"api/src/internal/apidata"
	"api/src/internal/config"
	"fmt"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func CORSMiddleware(c *gin.Context) {
	origin := c.Request.Header.Get("Origin")
	if config.AllowedOrigins[origin] {
		c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, PATCH, DELETE")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Max-Age", "86400")
	} else {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, PATCH, DELETE")
	}
	if c.Request.Method == "OPTIONS" {
		c.AbortWithStatus(http.StatusNoContent)
		return
	}
	c.Next()
}

func setTrustedProxies(r *gin.Engine) {
	proxies := config.Trustedproxies
	if len(proxies) == 0 {
		proxies = nil
	}
	if err := r.SetTrustedProxies(proxies); err != nil {
		fmt.Println("Invalid trusted proxies configuration:", err)
		os.Exit(1)
	}
}

// @title D&GINE API
// @schemes http https
// @x-tagGroups [{"name":"User","tags":["auth","account","users"]},{"name":"Game","tags":["rulesets", "characters","components","enums","nodes"]},{"name":"Others","tags":["img","apidata"]},{"name":"Dev","tags":["CRUDTEMPLATEs","dev"]}]

// @license.name Running on Docker

// @securityDefinitions.apikey  ApiKeyAuth
// @in                          header
// @name                        ApiKey

// @contact.name D&Gine Team
// @contact.url https://discord.gg/VUXSSHB4Zd

// @externalDocs.url https://github.com/D-Gine/API/blob/dev/README.md
func main() {
	port := ":" + os.Getenv("API_PORT")
	config.LoadConfig()
	database.ConnectDatabase()

	r := gin.New()
	r.Use(gin.Logger())   // Logs all requests
	r.Use(gin.Recovery()) // Catches any panics and returns a 500 error instead of crashing
	r.Use(CORSMiddleware)
	setTrustedProxies(r)

	{
		r.GET("/about.json", apidata.GetAbout)

		api := r.Group("/api", CORSMiddleware)
		api.GET("/health", apidata.GetHealthCheck)

		authGroup := api.Group("/auth")
		{
			authGroup.POST("/login", auth.Login)
			authGroup.POST("/register", auth.Register)
			authGroup.POST("/logout", auth.Logout)
		}

		devGroup := api.Group("/dev")
		{
			devGroup.POST("/callengine", dev.CallEngine)
		}

		accountGroup := api.Group("/account", auth.AuthenticateMiddleware)
		{
			accountGroup.GET("", account.ReadAccount)
			accountGroup.PUT("", account.UpdateAccount)
			accountGroup.DELETE("", account.DeleteAccount)
		}

		usersGroup := api.Group("/users", auth.AuthenticateMiddleware, auth.AdminMiddleware)
		{
			usersGroup.POST("", users.CreateUsers)
			usersGroup.GET("", users.ReadUsers)
			usersGroup.PUT("/id", users.UpdateUsers)
			usersGroup.DELETE("/id", users.DeleteUsers)
			usersGroup.GET("/id", users.ReadUsersId)
		}

		rulesetGroup := api.Group("/:ruleset_id")
		{
			enum_group := rulesetGroup.Group("/enums")
			{
				enum_group.POST("/get_by_restrictions", enums.GetEnumsByRestrictions)
			}

			characters_group := rulesetGroup.Group("/character")
			{
				characters_group.GET("/:id", characters.GetOneCharacter)
				characters_group.POST("/:id/validate", characters.ValidateCharacter)
				characters_group.POST("/create", characters.CreateCharater)
				characters_group.DELETE(":id", characters.DeleteCharater)
				characters_group.PUT(":id/save", characters.SaveCharacter)
				characters_group.PUT(":id/submit", characters.SubmitCharacter)
				characters_group.GET("/generate", characters.GenerateCharacter)

				characters_group.GET("/first_node", nodes.ReadRulesetFirstNode)
				characters_group.POST("/get_next_node/:target_node", nodes.GetNextNode)
			}
			nodeGroup := rulesetGroup.Group("/node")
			{
				nodeGroup.POST("/:id/validate", nodes.ValidateNode)
				nodeGroup.POST("/validate", nodes.ValidateNodes)
				nodeGroup.POST("/:id/generate", nodes.GenerateNode)
				nodeGroup.POST("/generate", nodes.GenerateNodes)

			}
			component_group := rulesetGroup.Group("/component")
			{
				component_group.POST("/:id/validate", components.ValidateComponent)
				component_group.POST("/validate", components.ValidateComponents)
				component_group.POST("/:id/generate", components.GenerateComponent)
				component_group.POST("/generate", components.GenerateComponents)
			}
			type_group := rulesetGroup.Group("/type")
			{
				type_group.GET("/:id", types.GetType)
				type_group.POST("/:id/validate", types.ValidateType)
				type_group.POST("/validate", types.ValidateTypes)
				type_group.POST("/:id/generate", types.GenerateType)
				type_group.POST("/generate", types.GenerateTypes)
			}
			rulesetGroup.GET("/spritesheet_config", rulesets.GetSpritesheet)
		}

		// rulesetsGroup := api.Group("/rulesets", auth.AuthenticateMiddleware, auth.AdminMiddleware)
		rulesetsGroup := api.Group("/rulesets")
		{
			rulesetsGroup.POST("", rulesets.CreateRulesets)
			rulesetsGroup.GET("", rulesets.ReadRulesets)
			rulesetsGroup.PUT("/:id", rulesets.UpdateRulesets)
			rulesetsGroup.DELETE("/:id", rulesets.DeleteRulesets)
			rulesetsGroup.GET("/:id", rulesets.ReadRulesetId)
		}

	}

	r.GET("/scalar", apidata.ScalarDoc)
	r.GET("/swagger/*any", ginSwagger.WrapHandler(
		swaggerfiles.Handler,
		ginSwagger.DefaultModelsExpandDepth(-1),
		ginSwagger.DocExpansion("none"),
	))

	// r.GET("/swagger/doc.json", func(c *gin.Context) {
	// 	c.Header("Content-Type", "application/json")
	// 	c.String(http.StatusOK, docs.SwaggerInfo.ReadDoc())
	// })

	img := r.Group("/img", CORSMiddleware)
	img.GET("/*filepath", fileserver.GetImage)

	fmt.Println("Listening and serving HTTP on " + port)
	if err := r.Run(port); err != nil {
		fmt.Println("Failed to start server:", err)
		os.Exit(1)
	}
}
