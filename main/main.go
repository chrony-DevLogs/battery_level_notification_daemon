package main

import (
	"log"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

var timer time.Duration = time.Second
var canWork bool = true

type battery struct {
	initStatus        string
	status            string
	initialCapacity   int16
	capacity          int16
	doNotifyStatus    bool
	doNotifyCapacity  bool
}

func (b *battery) notifyStatus() {
	b.doNotifyStatus = b.status != b.initStatus

	if b.doNotifyStatus {
		b.initStatus = b.status
		notify("Battery status: " + b.status)
	}
}

func (b *battery) notifyCapacity() {
	capacity := b.capacity
	initial := b.initialCapacity

	if capacity != initial && b.status == "Discharging" {
		switch capacity {
		case 8, 10, 15, 17, 20:
			notify("Battery low: " + strconv.Itoa(int(capacity)) + "%")
			b.initialCapacity = capacity
		}
	}
}

func (b *battery) captureStream(cap int16, status string) {
	b.capacity = cap
	b.status = status
}

func notify(msg string) {
	cmd := exec.Command("notify-send", msg)
	if err := cmd.Run(); err != nil {
		log.Println("Notification error:", err)
	}
}

func streamCapacity(ch chan int16) {
	for canWork {
		cmd := exec.Command("cat", "/sys/class/power_supply/BAT0/capacity")
		output, err := cmd.Output()
		if err != nil {
			log.Println("Capacity read error:", err)
			close(ch)
			return
		}
		val := strings.TrimSpace(string(output))
		intVal, err := strconv.Atoi(val)
		if err != nil {
			log.Println("Invalid capacity value:", err)
			close(ch)
			return
		}
		ch <- int16(intVal)
		time.Sleep(timer)
	}
	close(ch)
}

func streamStatus(ch chan string) {
	for canWork {
		cmd := exec.Command("cat", "/sys/class/power_supply/BAT0/status")
		output, err := cmd.Output()
		if err != nil {
			log.Println("Status read error:", err)
			close(ch)
			return
		}
		val := strings.TrimSpace(string(output))
		ch <- val
		time.Sleep(timer)
	}
	close(ch)
}

func main() {
	myBattery := battery{}

	capCh := make(chan int16)
	statusCh := make(chan string)

	go streamCapacity(capCh)
	go streamStatus(statusCh)

	for cap := range capCh {
		status, ok := <-statusCh
		if !ok {
			log.Println("Status channel closed")
			break
		}

		myBattery.captureStream(cap, status)
		myBattery.notifyStatus()
		myBattery.notifyCapacity()
	}
}