package server

import (
	"context"
	"net/http"

	"internal_transfer_system/internal/controller"
	"internal_transfer_system/internal/route"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type server struct {
	accountCtrl *controller.AccountController
	logger      *logrus.Logger
	server      *http.Server
	route       *route.Router
	// gestureService   service.GestureServiceInterface
}

func ProvideServer(accountCtrl *controller.AccountController, router *route.Router) *server {
	return &server{
		accountCtrl: accountCtrl,
		logger:      logrus.New(),
		// server: &http.Server{
		// 	Addr:    ":8080",
		// 	Handler: router.Mux,
		// },
		route: router,
	}
}

func (s *server) Run(ctx context.Context) error {
	ginRouter := gin.Default()

	s.route.RegisterRoutes(ginRouter)

	s.logger.Infof("starting server on port %d", 8080)

	ginRouter.Run(":8080")

	return nil
}

func (s *server) Close(ctx context.Context) error {
	s.logger.Info("shutting down server")
	return s.server.Shutdown(ctx)
}
