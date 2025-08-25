package main

import (
	"log"
	"sync"
	"sync/atomic"
)

type Account struct {
	Balance int64
	InTx    bool
}

// 使用原子加法
func transfer2(amount int64, accountFrom *Account, accountTo *Account) bool {
	//读取余额
	bal := atomic.LoadInt64(&accountFrom.Balance)
	//判断是否还有余额
	if bal < amount {
		return false
	}
	atomic.AddInt64(&accountTo.Balance, amount)
	atomic.AddInt64(&accountFrom.Balance, -amount)
	return true
}

// 使用加锁防止冲突1
var txMutex sync.Mutex

func transfer3(amount int64, accountFrom *Account, accountTo *Account) bool {
	txMutex.Lock()
	defer txMutex.Unlock()
	//读取余额
	bal := atomic.LoadInt64(&accountFrom.Balance)
	//判断是否还有余额
	if bal < amount {
		return false
	}
	atomic.AddInt64(&accountTo.Balance, amount)
	atomic.AddInt64(&accountFrom.Balance, -amount)
	return true
}

// main函数
func main() {
	log.Println("Info is")
	log.Println(GoID())
	log.Println("end ....")

}
