package helpers

import (
	"github.com/gorilla/websocket"
	"github.com/labstack/echo/v4"
	"goledger/utils"
	"net/http"
)

var (
	// connectionPool .
	connectedClients     map[*websocket.Conn]bool
	notificationsChannel chan Notification
)

// notification struct .
type Notification struct {
	// it contains authenticated user's username that sends notification .
	Sender string `json:"sender"`
	Title  string `json:"title"`
	Body   string `json:"body"`
	Type   string `json:"type"` // info, warning, etc .
	// payload can contains struct like Account or etc .
	Payload interface{} `json:"payload"`
}

type NotificationHelper struct {
}

/**
* initialize variables .
 */
func (*NotificationHelper) Initialize() {
	connectedClients = make(map[*websocket.Conn]bool)
	notificationsChannel = make(chan Notification)
}

/**
*  Upgrader specifies parameters for upgrading an HTTP connection to a
*  WebSocket connection.
 */
var upgrader websocket.Upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

/**
* handle websocket connections .
 */
func (*NotificationHelper) Handler(c echo.Context) error {

	// Upgrade upgrades the HTTP server connection to the WebSocket protocol.
	conn, err := upgrader.Upgrade(c.Response(), c.Request(), nil)

	if err != nil {
		utils.Log("error", err.Error())
		return err
	}
	defer conn.Close()

	// add new connection to connection pool .
	connectedClients[conn] = true
	for {
		var notification Notification
		err := conn.ReadJSON(&notification)

		if err != nil {
			utils.Log("error", err.Error())
			return err
		}

		// send notification signal .
		notificationsChannel <- notification
	}

	return nil
}

/**
* listen to new notifications and broadcast them .
 */
func (n *NotificationHelper) BroadCast() {
	for {
		// receive notification signal .
		notification := <-notificationsChannel
		// send notification to all connected clients .
		for conn := range connectedClients {
			err := conn.WriteJSON(&notification)
			if err != nil {
				utils.Log("error", err.Error())
				delete(connectedClients, conn)
			}
		}
	}
}
