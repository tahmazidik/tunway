package main

import (
	"fmt"
	"log"
	"net"
)

func main() {
	addr, err := net.ResolveUDPAddr("udp", ":8080")
	if err != nil {
		log.Printf("Адрес занят: %v", err)
		return
	}
	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		log.Printf("Ошибка прослушивания UDP-порта: %v", err)
		return
	}
	defer conn.Close()
	log.Printf("Сервер запущен на порту %s", addr.String())
	buffer := make([]byte, 1024)
	for {
		n, clientAddr, err := conn.ReadFromUDP(buffer)
		if err != nil {
			fmt.Println("Ошибка чтения данных:", err)
			continue
		}
		data := string(buffer[:n])
		fmt.Printf("Получено от %s: %s", clientAddr, data)
		_, err = conn.WriteToUDP(buffer[:n], clientAddr)
		if err != nil {
			fmt.Println("Ошибка записи данных:", err)
		}
	}
}
