package planes

import (
	"log"
	"math/rand"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

func PlanesWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("WebSocket upgrade error:", err)
		return
	}
	defer conn.Close()

	for {
		p := Plane{
			ID:       randomID(),
			Lat:      23.59 + rand.Float64(),
			Lon:      58.40 + rand.Float64(),
			Altitude: 30000 + rand.Intn(10000),
			Speed:    400 + rand.Intn(200),
		}
		conn.WriteJSON(p)
		time.Sleep(2 * time.Second)
	}
}

func randomID() string {
	const letters = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, 4)
	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}
	return string(b)
}
