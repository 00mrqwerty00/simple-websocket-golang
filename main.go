package main

import (
	"log"
	"net/http"
	"sort"
	"time"

	"github.com/gorilla/websocket"
	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/net"
	"github.com/shirou/gopsutil/v3/process"
	
	

)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true }, // allow all for demo
}

type wsFrame struct {
	Topic string      `json:"topic"`
	Data  interface{} `json:"data"`
}

type Resources struct {
	CPUPercent      float64 `json:"cpu"`
	MemUsed         uint64  `json:"memUsed"`
	MemTotal        uint64  `json:"memTotal"`
	MemUsedPercent  float64 `json:"memUsedPercent"`
	SwapUsed        uint64  `json:"swapUsed"`
	SwapTotal       uint64  `json:"swapTotal"`
	SwapUsedPercent float64 `json:"swapUsedPercent"`
	NetBytesSent    uint64  `json:"netBytesSent"`
	NetBytesRecv    uint64  `json:"netBytesRecv"`
	DiskUsed        uint64  `json:"diskUsed"`
	DiskTotal       uint64  `json:"diskTotal"`
	DiskUsedPercent float64 `json:"diskUsedPercent"`
	Timestamp       int64   `json:"ts"`
}

type ProcessInfo struct {
	Name   string  `json:"name"`
	PID    int32   `json:"pid"`
	CPU    float64 `json:"cpu"`
	Memory float32 `json:"memory"`
}

func gatherResources() (*Resources, error) {
	cpuPerc, _ := cpu.Percent(200*time.Millisecond, false)
	vm, _ := mem.VirtualMemory()
	sm, _ := mem.SwapMemory()
	nio, _ := net.IOCounters(true)
	du, _ := disk.Usage("/")

	var sent, recv uint64
	for _, n := range nio { 
		sent += n.BytesSent
		recv += n.BytesRecv
	}

	return &Resources{
		CPUPercent:      cpuPerc[0],
		MemUsed:         vm.Used,
		MemTotal:        vm.Total,
		MemUsedPercent:  vm.UsedPercent,
		SwapUsed:        sm.Used,
		SwapTotal:       sm.Total,
		SwapUsedPercent: sm.UsedPercent,
		NetBytesSent:    sent,
		NetBytesRecv:    recv,
		DiskUsed:        du.Used,
		DiskTotal:       du.Total,
		DiskUsedPercent: du.UsedPercent,
		Timestamp:       time.Now().Unix(),
	}, nil
}

func gatherTopProcesses(limit int) ([]ProcessInfo, error) {
	procs, err := process.Processes()
	if err != nil {
		return nil, err
	}
	list := []ProcessInfo{}
	for _, p := range procs {
		name, _ := p.Name()
		cpuPerc, _ := p.CPUPercent()
		memPerc, _ := p.MemoryPercent()
		if name == "" {
			continue
		}
		list = append(list, ProcessInfo{Name: name, PID: p.Pid, CPU: cpuPerc, Memory: memPerc})
	}
	sort.Slice(list, func(i, j int) bool { return list[i].CPU > list[j].CPU })
	if len(list) > limit {
		list = list[:limit]
	}
	return list, nil
}

func wsHandler(w http.ResponseWriter, r *http.Request) {
	conn, _ := upgrader.Upgrade(w, r, nil)
	defer conn.Close()

	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		// resources
		res, _ := gatherResources()
		_ = conn.WriteJSON(wsFrame{Topic: "resources", Data: res})

		// processes
		proc, _ := gatherTopProcesses(10)
		_ = conn.WriteJSON(wsFrame{Topic: "processes", Data: proc})
	}
}

func main() {
	http.HandleFunc("/ws", wsHandler)
	log.Println("✅ WebSocket server running at :8080/ws")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
