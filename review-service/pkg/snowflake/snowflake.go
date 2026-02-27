package snowflake

import (
	"errors"
	"time"

	sf "github.com/bwmarrin/snowflake"
)

var (
	InvalidInitParamError = errors.New("invalid init param")
	InvalidTimeError      = errors.New("invalid time")
)

var node *sf.Node

// Init 初始化雪花ID生成器
func Init(startTime string, machineID int64) error {
	if len(startTime) == 0 || machineID < 0 {
		return InvalidInitParamError
	}
	var st time.Time
	var err error
	st, err = time.Parse("2006-01-02", startTime)
	if err != nil {
		return InvalidTimeError
	}
	sf.Epoch = st.UnixNano() / 1000000
	node, err = sf.NewNode(machineID)
	if err != nil {
		return err
	}
	return nil
}

// GenerateID 生成ID
func GenerateID() int64 {
	return node.Generate().Int64()
}
