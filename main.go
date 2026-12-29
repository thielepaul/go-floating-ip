package main

import (
	"flag"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/vishvananda/netlink"
	"golang.org/x/sys/unix"
)

var mainHost = flag.String("main", "", "main host (leave empty if this is the main host)")
var thisHost = flag.String("this", "http://localhost:4000", "this host")
var interval = flag.Duration("interval", 1*time.Second, "interval in seconds")
var ip = flag.String("ip", "192.168.111.2", "ip address")
var ip6 = flag.String("ip6", "fd00:cafe::2", "ip6 address")
var interfaceName = flag.String("interface", "wlan0", "interface name")
var timeout = flag.Duration("timeout", 100*time.Millisecond, "timeout for health checks")

var link netlink.Link
var addr *netlink.Addr
var addr6 *netlink.Addr

var isActive = false

func main() {
	flag.Parse()

	var err error
	link, err = netlink.LinkByName(*interfaceName)
	if err != nil {
		log.Fatalf("Error getting link: %v\n", err)
	}
	addr, err = parseIPFlag(*ip)
	if err != nil {
		log.Fatalf("Error parsing IPv4 address: %v\n", err)
	}
	addr6, err = parseIPFlag(*ip6)
	if err != nil {
		log.Fatalf("Error parsing IPv6 address: %v\n", err)
	}
	if addr == nil && addr6 == nil {
		log.Fatalf("At least one of -ip or -ip6 must be configured\n")
	}

	shutdownSignals := make(chan os.Signal, 1)
	signal.Notify(shutdownSignals, os.Interrupt, syscall.SIGTERM)

	go func() {
		sig := <-shutdownSignals
		log.Printf("Received signal: %s. Cleaning up and exiting.", sig)
		removeIP()
		os.Exit(0)
	}()
	if addr != nil {
		netlink.AddrDel(link, addr) // Ensure IP is removed on startup
	}
	if addr6 != nil {
		netlink.AddrDel(link, addr6) // Ensure IPv6 is removed on startup
	}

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
	if addr != nil {
		log.Printf("Configuring IP %s\n", addr.IP)
		if err := netlink.AddrAdd(link, addr); err != nil {
			log.Printf("Error configuring IP: %v\n", err)
		}
	}
	if addr6 != nil {
		log.Printf("Configuring IPv6 %s\n", addr6.IP)
		if err := netlink.AddrAdd(link, addr6); err != nil {
			log.Printf("Error configuring IPv6: %v\n", err)
		}
	}
	isActive = true
}

func removeIP() {
	if !isActive {
		return
	}
	if addr != nil {
		log.Printf("Removing IP %s\n", addr.IP)
		if err := netlink.AddrDel(link, addr); err != nil {
			log.Printf("Error removing IP: %v\n", err)
		}
	}
	if addr6 != nil {
		log.Printf("Removing IPv6 %s\n", addr6.IP)
		if err := netlink.AddrDel(link, addr6); err != nil {
			log.Printf("Error removing IPv6: %v\n", err)
		}
	}
	isActive = false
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

func parseIPFlag(ipStr string) (*netlink.Addr, error) {
	if ipStr == "" {
		return nil, nil
	}
	var (
		parsed *netlink.Addr
		err    error
	)
	if parsedIP := net.ParseIP(ipStr); parsedIP != nil {
		cidr := "/32"
		if parsedIP.To4() == nil {
			cidr = "/128"
		}
		parsed, err = netlink.ParseAddr(ipStr + cidr)
	} else {
		parsed, err = netlink.ParseAddr(ipStr)
	}
	if err != nil {
		return nil, err
	}
	if parsed.IP.To4() == nil {
		parsed.Flags |= unix.IFA_F_NODAD
	}
	return parsed, nil
}
