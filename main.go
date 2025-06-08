package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/vishvananda/netlink"
)

var mainHost = flag.String("main", "", "main host (leave empty if this is the main host)")
var thisHost = flag.String("this", "http://localhost:4000", "this host")
var interval = flag.Duration("interval", 1*time.Second, "interval in seconds")
var ip = flag.String("ip", "192.168.111.2", "ip address")
var interfaceName = flag.String("interface", "wlan0", "interface name")
var timeout = flag.Duration("timeout", 100*time.Millisecond, "timeout for health checks")

var link netlink.Link
var addr *netlink.Addr

var isActive = false

func main() {
	flag.Parse()

	var err error
	link, err = netlink.LinkByName(*interfaceName)
	if err != nil {
		log.Fatalf("Error getting link: %v\n", err)
	}
	addr, err = netlink.ParseAddr(*ip + "/32")
	if err != nil {
		log.Fatalf("Error parsing address: %v\n", err)
	}

	shutdownSignals := make(chan os.Signal, 1)
	signal.Notify(shutdownSignals, os.Interrupt, syscall.SIGTERM)

	go func() {
		sig := <-shutdownSignals
		log.Printf("Received signal: %s. Cleaning up and exiting.", sig)
		removeIP()
		os.Exit(0)
	}()
	netlink.AddrDel(link, addr) // Ensure IP is removed on startup

	log.Println("Starting go-floating-ip")
	for {
		run()
		time.Sleep(*interval)
	}
}

func run() {
	if (*mainHost == "" || !checkOnline(*mainHost)) && checkOnline(*thisHost) {
		// Configure floating IP if we're the main host or if main host is down
		configureIP()
	} else {
		// Remove floating IP if we're not the active host
		removeIP()
	}
}

func configureIP() {
	if isActive {
		return
	}
	log.Printf("Configuring IP %s\n", addr.IP)
	if err := netlink.AddrAdd(link, addr); err != nil {
		log.Printf("Error configuring IP: %v\n", err)
	} else {
		isActive = true
	}
}

func removeIP() {
	if !isActive {
		return
	}
	log.Printf("Removing IP %s\n", addr.IP)
	if err := netlink.AddrDel(link, addr); err != nil {
		log.Printf("Error removing IP: %v\n", err)
	} else {
		isActive = false
	}
}

func checkOnline(addr string) bool {
	client := &http.Client{
		Timeout: *timeout,
	}
	resp, err := client.Get(addr)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == 200
}
