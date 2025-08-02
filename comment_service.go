package main

import (
	"strings"
	"sync"
	"time"
)

var (
	comments      = []Comment{}
	commentID     = 1
	commentsMutex sync.Mutex
	forbidden     = []string{"qwerty", "йцукен", "zxvbnm"}
)

func AddComment(newsID int, author, message string, parentID *int) Comment {
	commentsMutex.Lock()
	defer commentsMutex.Unlock()
	c := Comment{
		ID:       commentID,
		NewsID:   newsID,
		ParentID: parentID,
		Author:   author,
		Message:  message,
		Allowed:  nil,
	}
	comments = append(comments, c)
	commentID++
	return c
}

func GetComments(newsID int) []Comment {
	commentsMutex.Lock()
	defer commentsMutex.Unlock()
	result := []Comment{}
	for _, c := range comments {
		if c.NewsID == newsID && (c.Allowed == nil || (c.Allowed != nil && *c.Allowed)) {
			result = append(result, c)
		}
	}
	return result
}

// Фоновая горутина проверки комментариев на запрещённые слова
func StartModeration() {
	go func() {
		for {
			commentsMutex.Lock()
			for i := range comments {
				if comments[i].Allowed == nil {
					msg := strings.ToLower(comments[i].Message)
					blocked := false
					for _, bad := range forbidden {
						if strings.Contains(msg, bad) {
							blocked = true
							break
						}
					}
					val := !blocked
					comments[i].Allowed = &val
				}
			}
			commentsMutex.Unlock()
			time.Sleep(1 * time.Second) // уменьшает нагрузку на CPU
		}
	}()
}
