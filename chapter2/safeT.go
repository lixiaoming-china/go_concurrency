package main

import "sync"

type Mutex[T any] struct {
	mu    sync.Mutex
	value T
}

//初始化Mutex
func NewMutex[T any](initial T) *Mutex[T] {
	var m Mutex[T]
	m.value = initial
	return &m
}

//使用锁保护
func (m *Mutex[T]) Lock(f func(value *T)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	value := m.value
	f(&value)
	m.value = value
}

//读保护
func (m *Mutex[T]) Load() T {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.value
}

//写保护
func (m *Mutex[T]) Store(value T) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.value = value
}
