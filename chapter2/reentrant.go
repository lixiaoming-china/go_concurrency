package main

import (
	"fmt"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
)

// 可重入锁的goroutine实现
type RecursiveMutex struct {
	sync.Mutex
	owner     int64
	recursive int64
}

// 加锁
func (m *RecursiveMutex) Lock() {
	gid := GoID()
	//如果是持有锁的goroutine
	if atomic.LoadInt64(&m.owner) == gid {
		atomic.AddInt64(&m.recursive, 1)
		return
	}
	//第一次尝试加锁
	m.Mutex.Lock()
	atomic.StoreInt64(&m.owner, gid)
	atomic.StoreInt64(&m.recursive, 1)
}

// 释放锁
func (m *RecursiveMutex) Unlock() {
	//得到GID
	gid := GoID()
	//不是锁的goroutine
	if atomic.LoadInt64(&m.owner) != gid {
		panic("You are not the onwer of the Mutex")
	}
	recursion := atomic.AddInt64(&m.recursive, -1)
	if recursion != 0 {
		return
	}
	//将锁的goroutine设置为-1
	atomic.StoreInt64(&m.owner, -1)
	m.Mutex.Unlock()
}

// 得到goroutine的ID
func GoID() int64 {
	//缓存的数组
	var buf [64]byte
	//得到当前的goroutine的信息
	n := runtime.Stack(buf[:], false)
	//得到idFields
	idField := strings.Fields(strings.TrimPrefix(string(buf[:n]), "goroutine "))[0]
	//转换
	id, err := strconv.Atoi(idField)
	if err != nil {
		panic(fmt.Sprintf("Get goroutine Err : %v", err))
	}
	return int64(id)
}

// 基于Token的reentrantLock
type TokenRecursiveMutex struct {
	sync.Mutex
	genToken  int64
	token     int64
	recursive int32
}

// 生成一个新的token
func (m *TokenRecursiveMutex) GenToken() int64 {
	return atomic.AddInt64(&m.genToken, 1)
}

// 尝试加锁
func (m *TokenRecursiveMutex) Lock(token int64) {
	//如果传入token和m的token相等
	if atomic.LoadInt64(&m.token) == token {
		m.recursive++
		return
	}
	//第一次传入
	m.Mutex.Lock()
	atomic.StoreInt64(&m.token, token)
	atomic.StoreInt32(&m.recursive, 1)
}

// 解锁
func (m *TokenRecursiveMutex) Unlock(token int64) {
	//不是锁的主人
	if atomic.LoadInt64(&m.token) != token {
		panic("This is not the owner of Mutex")
	}
	recursion := atomic.AddInt32(&m.recursive, -1)
	if recursion != 0 {
		return
	}
	atomic.StoreInt64(&m.token, 0)
	m.Mutex.Unlock()
}
