package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"keys_keeper/internal/auth"
	"keys_keeper/internal/config"
	"keys_keeper/internal/db"

	"github.com/gin-gonic/gin"
)

type Server struct {
	DB     *db.DB
	Auth   *auth.Auth
	Config *config.Config
}

func New(database *db.DB, a *auth.Auth, cfg *config.Config) *Server {
	return &Server{DB: database, Auth: a, Config: cfg}
}

func (s *Server) Register(r *gin.Engine) {
	api := r.Group("/api")
	{
		api.GET("/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"status": "ok"})
		})
		api.POST("/login", s.login)
		api.POST("/logout", s.logout)
		api.GET("/me", s.me)

		authz := api.Group("")
		authz.Use(s.Auth.RequireAuth())
		{
			authz.GET("/platforms", s.listPlatforms)
			authz.POST("/platforms", s.createPlatform)
			authz.PATCH("/platforms/:id", s.updatePlatform)
			authz.DELETE("/platforms/:id", s.deletePlatform)
			authz.POST("/platforms/:id/keys/import", s.importKeys)
			authz.POST("/platforms/:id/take", s.takeKeys)
			authz.GET("/batches", s.listBatches)
			authz.GET("/batches/:id", s.getBatch)
			authz.GET("/stats", s.stats)
			authz.POST("/settings/api-key", s.genAPIKey)
			authz.DELETE("/settings/api-key", s.clearAPIKey)
			authz.POST("/settings/password", s.changePassword)
		}
	}
}

func fail(c *gin.Context, code int, msg string) {
	c.JSON(code, gin.H{"error": msg})
}

func (s *Server) login(c *gin.Context) {
	var body struct {
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		fail(c, http.StatusBadRequest, "invalid json")
		return
	}
	if err := s.Auth.Login(c.Writer, c.Request, body.Password); err != nil {
		if err.Error() == "too many attempts" {
			fail(c, http.StatusTooManyRequests, err.Error())
			return
		}
		fail(c, http.StatusUnauthorized, "invalid password")
		return
	}
	m := s.Auth.Me(c.Request)
	m.LoggedIn = true
	c.JSON(http.StatusOK, m)
}

func (s *Server) logout(c *gin.Context) {
	s.Auth.Logout(c.Writer, c.Request)
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (s *Server) me(c *gin.Context) {
	c.JSON(http.StatusOK, s.Auth.Me(c.Request))
}

func (s *Server) listPlatforms(c *gin.Context) {
	list, err := s.DB.ListPlatforms()
	if err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	c.JSON(http.StatusOK, list)
}

func (s *Server) createPlatform(c *gin.Context) {
	var body struct {
		Name  string `json:"name"`
		Note  string `json:"note"`
		Color string `json:"color"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		fail(c, http.StatusBadRequest, "invalid json")
		return
	}
	p, err := s.DB.CreatePlatform(body.Name, body.Note, body.Color)
	if err != nil {
		fail(c, http.StatusBadRequest, err.Error())
		return
	}
	c.JSON(http.StatusCreated, p)
}

func (s *Server) updatePlatform(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		fail(c, http.StatusBadRequest, "bad id")
		return
	}
	var body map[string]any
	if err := c.ShouldBindJSON(&body); err != nil {
		fail(c, http.StatusBadRequest, "invalid json")
		return
	}
	var name, note, color *string
	if v, ok := body["name"].(string); ok {
		name = &v
	}
	if v, ok := body["note"].(string); ok {
		note = &v
	}
	if v, ok := body["color"].(string); ok {
		color = &v
	}
	p, err := s.DB.UpdatePlatform(id, name, note, color)
	if err != nil {
		fail(c, http.StatusBadRequest, err.Error())
		return
	}
	c.JSON(http.StatusOK, p)
}

func (s *Server) deletePlatform(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		fail(c, http.StatusBadRequest, "bad id")
		return
	}
	if err := s.DB.DeletePlatform(id); err != nil {
		fail(c, http.StatusBadRequest, err.Error())
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (s *Server) importKeys(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		fail(c, http.StatusBadRequest, "bad id")
		return
	}
	var body struct {
		Text string `json:"text"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		fail(c, http.StatusBadRequest, "invalid json")
		return
	}
	res, err := s.DB.ImportKeys(id, body.Text)
	if err != nil {
		fail(c, http.StatusBadRequest, err.Error())
		return
	}
	c.JSON(http.StatusOK, res)
}

func (s *Server) takeKeys(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		fail(c, http.StatusBadRequest, "bad id")
		return
	}
	var body struct {
		Count  int    `json:"count"`
		Format string `json:"format"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		fail(c, http.StatusBadRequest, "invalid json")
		return
	}
	via := "web"
	if s.Auth.APIKeyOK(c.Request) && !s.Auth.SessionOK(c.Request) {
		via = "api"
	}
	res, err := s.DB.TakeKeys(id, body.Count, body.Format, via)
	if err != nil {
		if strings.Contains(err.Error(), "insufficient") {
			fail(c, http.StatusConflict, err.Error())
			return
		}
		fail(c, http.StatusBadRequest, err.Error())
		return
	}
	c.JSON(http.StatusOK, res)
}

func (s *Server) stats(c *gin.Context) {
	st, err := s.DB.Stats(s.Config.LowStockThreshold)
	if err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	c.JSON(http.StatusOK, st)
}

func (s *Server) listBatches(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	list, err := s.DB.ListTakeBatches(limit)
	if err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	c.JSON(http.StatusOK, list)
}

func (s *Server) getBatch(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		fail(c, http.StatusBadRequest, "bad id")
		return
	}
	b, err := s.DB.GetTakeBatch(id)
	if err != nil {
		fail(c, http.StatusNotFound, err.Error())
		return
	}
	c.JSON(http.StatusOK, b)
}

func (s *Server) genAPIKey(c *gin.Context) {
	if !s.Auth.SessionOK(c.Request) {
		fail(c, http.StatusForbidden, "login required to manage api key")
		return
	}
	res, err := s.Auth.GenerateAPIKey()
	if err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	c.JSON(http.StatusOK, res)
}

func (s *Server) clearAPIKey(c *gin.Context) {
	if !s.Auth.SessionOK(c.Request) {
		fail(c, http.StatusForbidden, "login required to manage api key")
		return
	}
	if err := s.Auth.ClearAPIKey(); err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (s *Server) changePassword(c *gin.Context) {
	if !s.Auth.SessionOK(c.Request) {
		fail(c, http.StatusForbidden, "login required")
		return
	}
	var body struct {
		Current string `json:"current"`
		New     string `json:"new"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		fail(c, http.StatusBadRequest, "invalid json")
		return
	}
	body.New = strings.TrimSpace(body.New)
	if body.New == "" {
		fail(c, http.StatusBadRequest, "new password required")
		return
	}
	if !s.Auth.CheckPassword(body.Current) {
		fail(c, http.StatusUnauthorized, "current password incorrect")
		return
	}
	s.Config.Password = body.New
	if err := s.Config.Save(); err != nil {
		fail(c, http.StatusInternalServerError, err.Error())
		return
	}
	s.Auth.SetPassword(body.New)
	_ = s.Auth.ClearAllSessions()
	s.Auth.Logout(c.Writer, c.Request)
	c.JSON(http.StatusOK, gin.H{"ok": true})
}
