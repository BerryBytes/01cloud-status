package controller

import (
	// "fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/berrybytes/01cloud-status/pkg/v1/middleware"
	"github.com/berrybytes/01cloud-status/pkg/v1/models"

	"github.com/gin-gonic/contrib/static"
	"github.com/gin-gonic/gin"
)

func (server *Server) setupRouter() {
	server.router.Use(middleware.CORSMiddleware())
	server.router.Use(static.Serve("/", static.LocalFile("./frontend/dist", true)))
	server.router.Use(static.Serve("/history", static.LocalFile("./frontend/dist", true)))

	apiRoutes := server.router.Group("/api/v1")
	server.setupRoutes(apiRoutes)
}

func (server *Server) setupRoutes(routes *gin.RouterGroup) {
	routes.GET("", server.homePage)
	routes.GET("/history", server.historyPage)
}

func (server *Server) homePage(ctx *gin.Context) {
	// msg, _ := server.service.GetEvents("default")
	msg, _ := server.service.GetServiceStatus()
	ctx.JSON(http.StatusOK, msg)

	// conn, err := websocket.Upgrader.Upgrade(ctx.Writer, ctx.Request, nil)
	// if err != nil {
	// 	logrus.Error(err)
	// 	ctx.JSON(http.StatusServiceUnavailable, "can't upgrade connection")
	// }

	// defer conn.Close()

}

func (server *Server) historyPage(ctx *gin.Context) {
	page, _ := strconv.Atoi(ctx.Query("page"))
	limit, err := strconv.Atoi(ctx.Query("limit"))

	if err != nil || limit < 1 {
		limit = 10
	}

	endDate := time.Now().Format("2006-01-02")
	startDate := time.Now().AddDate(0, -1, 0).Format("2006-01-02")

	if ctx.Query("startDate") != "" && ctx.Query("endDate") != "" {
		startDate = ctx.Query("startDate")
		endDate = ctx.Query("endDate")
	}
	// fmt.Println("startDate: ", startDate, " endDate: ", endDate)

	query := models.QueryParams{
		Page:  page,
		Limit: limit,

		ServiceName: ctx.Query("serviceName"),
		QueryText:   ctx.Query("queryText"),
		StartDate:   startDate,
		EndDate:     endDate,
	}

	// eventLogs, nextCur, prevCur, hasNext, hasPrev, err := server.dbsvc.GetEvents(uint(cursor), ctx.Query("dir"), 10)
	eventLogs, size, err := server.dbsvc.GetEvents(query)

	if err != nil {
		ctx.JSON(http.StatusNotFound, "can't get events")
		return
	}

	responseLogs := make([]models.ResponseLogs, len(eventLogs))
	for i, log := range eventLogs {
		responseLogs[i].Name = log.Name
		responseLogs[i].Message = log.Message
		responseLogs[i].CreatedAt = log.CreatedAt
		responseLogs[i].Reason = log.Reason
		responseLogs[i].DisplayMsg = log.DisplayMsg
	}

	response := models.Response{
		Logs:        responseLogs,
		Count:       size,
		ServiceList: strings.Split(os.Getenv("SERVICES"), ","),
	}

	// fmt.Println("Response: ", response.Logs)
	// fmt.Println("Response: ", response.Count)

	ctx.JSON(http.StatusOK, response)
}
