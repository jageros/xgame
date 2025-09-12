package main

import (
	"encoding/json"
	"errors"
	"log"
	"xgame/internal/model"

	"github.com/nats-io/nats.go"
)

func main() {
	// 连接 NATS
	nc, _ := nats.Connect(nats.DefaultURL)
	defer nc.Close()

	// JetStream 上下文
	js, _ := nc.JetStream()

	// 创建流（存储下注消息）
	js.AddStream(&nats.StreamConfig{
		Name:     "BET_STREAM",
		Subjects: []string{"bet.dragon_tiger"},
		Storage:  nats.FileStorage, // 持久化存盘
	})

	// 拉模式消费者
	sub, _ := js.PullSubscribe("bet.dragon_tiger", "dragon_tiger_consumer-2")

	for {
		msgs, err := sub.Fetch(10) // 一次拉10条
		if err != nil {
			if errors.Is(err, nats.ErrTimeout) {
				continue
			}
			log.Println("fetch error:", err)
			continue
		}
		for _, m := range msgs {
			var bet model.BetMessage
			if err := json.Unmarshal(m.Data, &bet); err != nil {
				log.Println("json decode error:", err)
				m.Nak() // 解析失败，可重试
				continue
			}

			// TODO: 业务逻辑 —— 写数据库/更新房间状态/广播结果
			log.Printf("处理下注: player=%s side=%s amount=%.2f", bet.PlayerID, bet.BetSide, bet.BetAmount)

			m.Ack() // 确认已处理
		}
	}
}
