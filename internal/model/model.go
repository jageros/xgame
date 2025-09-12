package model

type BetMessage struct {
	GameID    string  `json:"game_id"`    // 房间/局号
	PlayerID  string  `json:"player_id"`  // 玩家ID
	BetSide   string  `json:"bet_side"`   // dragon / tiger / tie
	BetAmount float64 `json:"bet_amount"` // 下注金额
	Timestamp int64   `json:"timestamp"`  // 时间戳
}
