package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/gorilla/mux"
)

var ctx = context.Background()
var rdb *redis.Client

type SignResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

type SignStatus struct {
	Year        int      `json:"year"`
	Month       int      `json:"month"`
	Today       string   `json:"today"`
	TodaySigned bool     `json:"todaySigned"`
	SignDays    []int    `json:"signDays"`
}

func initRedis() {
	rdb = redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "",
		DB:       0,
	})

	_, err := rdb.Ping(ctx).Result()
	if err != nil {
		fmt.Printf("Redis连接失败: %v\n", err)
	} else {
		fmt.Println("Redis连接成功")
	}
}

func getDateKey(year int, month int, day int) string {
	return fmt.Sprintf("sign:%04d-%02d-%02d", year, month, day)
}

func checkInHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	userIDStr := r.URL.Query().Get("user_id")
	if userIDStr == "" {
		userIDStr = "1"
	}

	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		json.NewEncoder(w).Encode(SignResponse{
			Success: false,
			Message: "无效的用户ID",
		})
		return
	}

	now := time.Now()
	dateKey := getDateKey(now.Year(), int(now.Month()), now.Day())

	isSet, err := rdb.GetBit(ctx, dateKey, userID).Result()
	if err != nil {
		json.NewEncoder(w).Encode(SignResponse{
			Success: false,
			Message: "签到失败，请稍后重试",
		})
		return
	}

	if isSet == 1 {
		json.NewEncoder(w).Encode(SignResponse{
			Success: false,
			Message: "今日已签到",
		})
		return
	}

	_, err = rdb.SetBit(ctx, dateKey, userID, 1).Result()
	if err != nil {
		json.NewEncoder(w).Encode(SignResponse{
			Success: false,
			Message: "签到失败，请稍后重试",
		})
		return
	}

	rdb.Expire(ctx, dateKey, 30*24*time.Hour)

	json.NewEncoder(w).Encode(SignResponse{
		Success: true,
		Message: "签到成功",
	})
}

func statusHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	userIDStr := r.URL.Query().Get("user_id")
	if userIDStr == "" {
		userIDStr = "1"
	}

	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		json.NewEncoder(w).Encode(SignResponse{
			Success: false,
			Message: "无效的用户ID",
		})
		return
	}

	now := time.Now()
	year := now.Year()
	month := int(now.Month())

	firstDay := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.Local)
	lastDay := firstDay.AddDate(0, 1, -1)
	totalDays := lastDay.Day()

	signDays := []int{}
	todaySigned := false
	today := now.Day()

	for day := 1; day <= totalDays; day++ {
		dateKey := getDateKey(year, month, day)
		isSet, err := rdb.GetBit(ctx, dateKey, userID).Result()
		if err == nil && isSet == 1 {
			signDays = append(signDays, day)
			if day == today {
				todaySigned = true
			}
		}
	}

	status := SignStatus{
		Year:        year,
		Month:       month,
		Today:       fmt.Sprintf("%04d-%02d-%02d", year, month, today),
		TodaySigned: todaySigned,
		SignDays:    signDays,
	}

	json.NewEncoder(w).Encode(SignResponse{
		Success: true,
		Message: "获取成功",
		Data:    status,
	})
}

func main() {
	initRedis()

	r := mux.NewRouter()

	r.HandleFunc("/api/sign/checkin", checkInHandler).Methods("POST", "OPTIONS")
	r.HandleFunc("/api/sign/status", statusHandler).Methods("GET", "OPTIONS")

	fmt.Println("服务器启动在 http://localhost:8080")
	http.ListenAndServe(":8080", r)
}
