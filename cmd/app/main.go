package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"time"

	"github.com/go-ping/ping"
)

func main() {
	var host string
	var intervalSec int

	fmt.Print("Введите адрес (например: google.com или 8.8.8.8): ")
	fmt.Scanln(&host)

	fmt.Print("Введите интервал пинга (в секундах): ")
	fmt.Scanln(&intervalSec)

	logFile, err := os.OpenFile("ping.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		fmt.Println("Ошибка открытия файла:", err)
		return
	}
	defer logFile.Close()

	multiWriter := io.MultiWriter(os.Stdout, logFile)
	logger := log.New(multiWriter, "", log.LstdFlags)

	logger.Println("Старт мониторинга:", host)

	for {
		result := pingHost(host)

		if result.success {
			logger.Printf("[OK] %s | время=%v\n", host, result.rtt)
		} else {
			logger.Printf("[FAIL] %s | ошибка=%v\n", host, result.err)
		}

		time.Sleep(time.Duration(intervalSec) * time.Second)
	}
}

type pingResult struct {
	success bool
	rtt     time.Duration
	err     error
}

func pingHost(host string) pingResult {
	pinger, err := ping.NewPinger(host)
	if err != nil {
		return pingResult{false, 0, err}
	}

	pinger.Count = 1
	pinger.Timeout = 5 * time.Second

	pinger.SetPrivileged(true)

	err = pinger.Run()
	if err != nil {
		return pingResult{false, 0, err}
	}

	stats := pinger.Statistics()

	if stats.PacketsRecv == 0 {
		return pingResult{false, 0, fmt.Errorf("нет ответа")}
	}

	return pingResult{true, stats.AvgRtt, nil}
}