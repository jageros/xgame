package main

import (
	"encoding/json"
	"fmt"
	"log"
	"time"
	"xgame/internal/model"

	"github.com/nats-io/nats.go"
)

func main() {
	nc, _ := nats.Connect(nats.DefaultURL)
	defer nc.Close()

	js, _ := nc.JetStream()
	start := time.Now()
	for i := 0; i < 10; i++ {
		bet := model.BetMessage{
			GameID:    fmt.Sprintf("room_%d", i),
			PlayerID:  fmt.Sprintf("player_%d", i),
			BetSide:   "dragon",
			BetAmount: float64(i),
			Timestamp: time.Now().Unix(),
		}

		data, _ := json.Marshal(bet)
		_, err := js.Publish("bet.dragon_tiger", data)
		if err != nil {
			log.Fatal("publish error:", err)
		}

		log.Println("下注消息已发送")
	}
	fmt.Println("take: ", time.Since(start))
}
