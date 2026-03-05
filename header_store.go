package cluster

import (
	"context"
	"sync"
	"time"

	"github.com/bwmarrin/snowflake"
)

// headerStore хранит заголовки последних полученных пакетов.
// Это нужно потому, что broadcast может придти в одну ноду несколько
// раз и что-бы не выносить логику (обработано или нет) в клиента -
// решено сделать это внутри библиотеки.
// Требования:
// 1. Периодическая очистка (что-бы не было "утечки памяти")
// 2. Хранение последних X записей или записей за последние X минут. X минут - наверное предпочтительнее
// 3. Скорость работы - проверки и добавления
//
// Варианты реализации: основа - везде map[messageHeader.ID]messageHeader
//
// 1. Самое простое - для удаления придется брать все ключи, сортировать и потом удалять
// 2. Рядом с мапой вести какой-то слайс. Добавлять туда ключи в порядке получения. Из негативного - может случиться так, что ключи
// не строго по времени отсортированы. Например, если 2 сообщения от двух нод с несинхронизированным временем. Наверное можно пренебречь.
type headerStore struct {
	headers map[int64]messageHeader
	times   []int64
	ttl     int
	gcSleep int
	m       sync.Mutex
}

func (h *headerStore) startGC(ctx context.Context) {
	go func() {
	loop:
		for {
			select {
			case <-time.After(time.Duration(h.gcSleep) * time.Second):
				h.clean()
			case <-ctx.Done():
				break loop
			}
		}
	}()
}

func (h *headerStore) clean() {
	h.m.Lock()
	defer h.m.Unlock()
	if len(h.times) == 0 {
		return
	}
	now := time.Now().UnixMilli()

	if h.times[0]+int64(h.ttl) >= now {
		return
	}

	var last int
	for last = 0; last < len(h.times); last++ {
		if h.times[last]+int64(h.ttl) < now {
			delete(h.headers, h.times[last])
		} else {
			break
		}
	}

	if last == len(h.times) {
		h.times = []int64{}
		return
	}
	tmp := make([]int64, len(h.times)-last-1)
	copy(tmp, h.times[last-1:])
	h.times = tmp
}

func (h *headerStore) store(hdr messageHeader) bool {
	h.m.Lock()
	defer h.m.Unlock()
	id := snowflake.ParseInt64(hdr.ID).Time()
	if _, ok := h.headers[id]; ok {
		return false
	}
	h.headers[id] = hdr
	h.times = append(h.times, id)

	return true
}
