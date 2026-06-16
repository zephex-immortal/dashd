package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
)

//go:embed static
var staticFiles embed.FS

// ========================================
// STRUCTS
// ========================================

type SysInfo struct {
	System     SystemSection  `json:"system"`
	CPU        CPUSection     `json:"cpu"`
	Memory     MemorySection  `json:"memory"`
	Disks      []DiskSection  `json:"disks"`
	IO         []IOSection    `json:"io"`
	Network    NetworkSection `json:"network"`
	Procs      []ProcSection  `json:"procs"`
	ProcSum    ProcSummary    `json:"proc_summary"`
	Sockets    SocketSection  `json:"sockets"`
	Sensors    SensorSection  `json:"sensors"`
	Kernel     KernelSection  `json:"kernel"`
	Security   SecuritySection `json:"security"`
	Users      UserSection    `json:"users"`
	Boot       BootSection    `json:"boot"`
	Timestamp  string         `json:"timestamp"`
}

type SystemSection struct {
	Hostname       string  `json:"hostname"`
	OS             string  `json:"os"`
	KernelRelease  string  `json:"kernel_release"`
	Architecture   string  `json:"arch"`
	Uptime         string  `json:"uptime"`
	UptimeSeconds  float64 `json:"uptime_secs"`
	BootTime       string  `json:"boot_time"`
	Virtualization string  `json:"virt"`
	MachineID      string  `json:"machine_id"`
}

type CPUSection struct {
	Model        string    `json:"model"`
	Cores        int       `json:"cores"`
	Threads      int       `json:"threads"`
	Sockets      int       `json:"sockets"`
	Microcode    string    `json:"microcode"`
	CacheL1D     string    `json:"cache_l1d"`
	CacheL1I     string    `json:"cache_l1i"`
	CacheL2      string    `json:"cache_l2"`
	CacheL3      string    `json:"cache_l3"`
	Usage        float64   `json:"usage"`
	PerCore      []float64 `json:"per_core"`
	User         float64   `json:"user"`
	System       float64   `json:"system"`
	Nice         float64   `json:"nice"`
	Idle         float64   `json:"idle"`
	IOWait       float64   `json:"iowait"`
	IRQ          float64   `json:"irq"`
	SoftIRQ      float64   `json:"softirq"`
	Steal        float64   `json:"steal"`
	Guest        float64   `json:"guest"`
	Load1        float64   `json:"load_1"`
	Load5        float64   `json:"load_5"`
	Load15       float64   `json:"load_15"`
	RunningProcs int       `json:"running_procs"`
	TotalProcs   int       `json:"total_procs"`
	CtxSwitches  int64     `json:"ctx_switches"`
	Interrupts   int64     `json:"interrupts"`
	SoftIRQs     int64     `json:"softirqs"`
	Forks        int64     `json:"forks"`
	FreqMHz      float64   `json:"freq_mhz"`
	BogoMIPS     float64   `json:"bogo_mips"`
	Governor     string    `json:"governor"`
}

type MemorySection struct {
	Total        uint64  `json:"total"`
	Available    uint64  `json:"available"`
	Used         uint64  `json:"used"`
	Free         uint64  `json:"free"`
	UsedPct      float64 `json:"used_pct"`
	Buffers      uint64  `json:"buffers"`
	Cached       uint64  `json:"cached"`
	SwapCached   uint64  `json:"swap_cached"`
	SwapTotal    uint64  `json:"swap_total"`
	SwapUsed     uint64  `json:"swap_used"`
	SwapFree     uint64  `json:"swap_free"`
	Active       uint64  `json:"active"`
	Inactive     uint64  `json:"inactive"`
	Dirty        uint64  `json:"dirty"`
	Writeback    uint64  `json:"writeback"`
	Mapped       uint64  `json:"mapped"`
	PageTables   uint64  `json:"page_tables"`
	SReclaimable uint64  `json:"sreclaimable"`
	SUnreclaim   uint64  `json:"sunreclaim"`
	HugePageSize uint64  `json:"hugepage_size"`
	DirectMap4K  uint64  `json:"direct_map_4k"`
	DirectMap2M  uint64  `json:"direct_map_2m"`
}

type DiskSection struct {
	Mount      string  `json:"mount"`
	Device     string  `json:"device"`
	FSType     string  `json:"fstype"`
	Total      uint64  `json:"total"`
	Used       uint64  `json:"used"`
	Free       uint64  `json:"free"`
	UsedPct    float64 `json:"used_pct"`
	Inodes     uint64  `json:"inodes"`
	InodesFree uint64  `json:"inodes_free"`
	InodePct   float64 `json:"inode_pct"`
	Opts       string  `json:"opts"`
	Model      string  `json:"model"`
	Serial     string  `json:"serial"`
}

type IOSection struct {
	Device       string `json:"device"`
	Reads        uint64 `json:"reads"`
	Writes       uint64 `json:"writes"`
	ReadBytes    uint64 `json:"read_bytes"`
	WriteBytes   uint64 `json:"write_bytes"`
	ReadTime     uint64 `json:"read_time_ms"`
	WriteTime    uint64 `json:"write_time_ms"`
	IOTime       uint64 `json:"io_time_ms"`
	WeightedTime uint64 `json:"weighted_time_ms"`
	Discards     uint64 `json:"discards"`
}

type NetworkSection struct {
	Interfaces []NetInterface `json:"interfaces"`
	TCP        TCPStats       `json:"tcp"`
	UDP        UDPStats       `json:"udp"`
	RouteCount int            `json:"route_count"`
	ARPCount   int            `json:"arp_count"`
	DNS        []string       `json:"dns"`
}

type NetInterface struct {
	Name      string `json:"name"`
	MAC       string `json:"mac"`
	MTU       int    `json:"mtu"`
	Speed     string `json:"speed"`
	Duplex    string `json:"duplex"`
	State     string `json:"state"`
	RxBytes   uint64 `json:"rx_bytes"`
	RxPackets uint64 `json:"rx_packets"`
	RxErrors  uint64 `json:"rx_errors"`
	RxDrop    uint64 `json:"rx_drop"`
	TxBytes   uint64 `json:"tx_bytes"`
	TxPackets uint64 `json:"tx_packets"`
	TxErrors  uint64 `json:"tx_errors"`
	TxDrop    uint64 `json:"tx_drop"`
	Multicast uint64 `json:"multicast"`
}

type TCPStats struct {
	ActiveOpens    uint64  `json:"active_opens"`
	PassiveOpens   uint64  `json:"passive_opens"`
	InSegs         uint64  `json:"in_segs"`
	OutSegs        uint64  `json:"out_segs"`
	RetransSegs    uint64  `json:"retrans_segs"`
	RetransPct     float64 `json:"retrans_pct"`
	CurrEstab      uint64  `json:"curr_estab"`
	TimeWait       int     `json:"time_wait"`
	Established    int     `json:"established"`
	CloseWait      int     `json:"close_wait"`
	Listening      int     `json:"listening"`
}

type UDPStats struct {
	InDatagrams    uint64 `json:"in_datagrams"`
	OutDatagrams   uint64 `json:"out_datagrams"`
	InErrors       uint64 `json:"in_errors"`
	NoPorts        uint64 `json:"no_ports"`
	RcvbufErrors   uint64 `json:"rcvbuf_errors"`
	SndbufErrors   uint64 `json:"sndbuf_errors"`
}

type ProcSection struct {
	PID     int     `json:"pid"`
	Name    string  `json:"name"`
	State   string  `json:"state"`
	CPU_Pct float64 `json:"cpu_pct"`
	MemPct  float64 `json:"mem_pct"`
	RSS_MB  float64 `json:"rss_mb"`
	VSZ_MB  float64 `json:"vsz_mb"`
	Threads int     `json:"threads"`
	FDCount int     `json:"fd_count"`
	Nice    int     `json:"nice"`
}

type ProcSummary struct {
	Total    int `json:"total"`
	Running  int `json:"running"`
	Sleeping int `json:"sleeping"`
	Zombie   int `json:"zombie"`
	MaxPID   int `json:"max_pid"`
	Threads  int `json:"threads"`
}

type SocketSection struct {
	ListenPorts  []PortInfo     `json:"listen_ports"`
	ConnsByState map[string]int `json:"conns_by_state"`
	UnixSockets  int            `json:"unix_sockets"`
}

type PortInfo struct {
	Port     int    `json:"port"`
	Protocol string `json:"protocol"`
	Process  string `json:"process"`
	State    string `json:"state"`
}

type SensorSection struct {
	CPU_Temp    string  `json:"cpu_temp"`
	CPU_Temp_C  float64 `json:"cpu_temp_c"`
	CoreTemps   []float64 `json:"core_temps"`
}

type KernelSection struct {
	Modules      []string `json:"modules"`
	RandomEntropy int     `json:"random_entropy"`
	MaxFiles      uint64  `json:"max_files"`
	OpenFiles     uint64  `json:"open_files"`
	MaxPID        int     `json:"max_pid"`
	Hostname      string  `json:"hostname"`
}

type SecuritySection struct {
	SELinux       string `json:"selinux"`
	AppArmor      string `json:"apparmor"`
	FirewallRules int    `json:"firewall_rules"`
}

type UserSection struct {
	LoggedIn []string `json:"logged_in"`
}

type BootSection struct {
	BootID    string `json:"boot_id"`
	KernelCmd string `json:"kernel_cmd"`
}

// ========================================
// HELPERS
// ========================================

func readSmallFile(path string) string {
	b, err := os.ReadFile(path)
	if err != nil { return "" }
	return strings.TrimSpace(string(b))
}

func readFirstField(path string) string {
	s := readSmallFile(path)
	fields := strings.Fields(s)
	if len(fields) > 0 { return fields[0] }
	return s
}

func readInt(path string) int {
	v, _ := strconv.Atoi(readFirstField(path))
	return v
}

func readUint(path string) uint64 {
	v, _ := strconv.ParseUint(readFirstField(path), 10, 64)
	return v
}

func readFloat(path string) float64 {
	v, _ := strconv.ParseFloat(readFirstField(path), 64)
	return v
}

func fmtUptime(secs float64) string {
	d := int(secs) / 86400
	h := (int(secs) % 86400) / 3600
	m := (int(secs) % 3600) / 60
	s := int(secs) % 60
	if d > 0 { return fmt.Sprintf("%dd %dh %dm %ds", d, h, m, s) }
	if h > 0 { return fmt.Sprintf("%dh %dm %ds", h, m, s) }
	return fmt.Sprintf("%dm %ds", m, s)
}

func getHostname() string {
	h, _ := os.Hostname()
	return h
}

// ========================================
// COLLECTORS
// ========================================

func collectSystem() SystemSection {
	data, _ := os.ReadFile("/proc/stat")
	btVal := uint64(0)
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "btime") {
			fields := strings.Fields(line)
			if len(fields) >= 2 { btVal, _ = strconv.ParseUint(fields[1], 10, 64) }
		}
	}
	bootTime := ""
	if btVal > 0 { bootTime = time.Unix(int64(btVal), 0).Format(time.RFC3339) }
	virt := readSmallFile("/sys/hypervisor/type")
	if virt == "" { virt = "unknown" }
	return SystemSection{
		Hostname: getHostname(), OS: runtime.GOOS,
		KernelRelease: readFirstField("/proc/sys/kernel/osrelease"),
		Architecture: runtime.GOARCH,
		Uptime: fmtUptime(readFloat("/proc/uptime")),
		UptimeSeconds: readFloat("/proc/uptime"),
		BootTime: bootTime, Virtualization: virt,
		MachineID: readFirstField("/etc/machine-id"),
	}
}

func collectCPU() CPUSection {
	ci, _ := os.ReadFile("/proc/cpuinfo")
	lines := strings.Split(string(ci), "\n")
	model := ""; cores := 0; threads := 0; sockets := 0
	microcode := ""; bogo := 0.0
	l1d, l1i, l2, l3 := "", "", "", ""
	var freqSum float64; freqCount := 0
	seenSocket := make(map[int]bool)
	for _, line := range lines {
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 { continue }
		k := strings.TrimSpace(parts[0]); v := strings.TrimSpace(parts[1])
		switch k {
		case "model name": if model == "" { model = v }
		case "cpu cores": cores, _ = strconv.Atoi(v)
		case "siblings": threads, _ = strconv.Atoi(v)
		case "physical id": sid, _ := strconv.Atoi(v); seenSocket[sid] = true
		case "microcode": microcode = v
		case "cpu MHz": f, _ := strconv.ParseFloat(v, 64); if f > 0 { freqSum += f; freqCount++ }
		case "bogomips": b, _ := strconv.ParseFloat(v, 64); if b > 0 { bogo = b }
		case "cache size": if l2 == "" { l2 = v }
		}
	}
	sockets = len(seenSocket)
	if cores == 0 { cores = threads }
	for i := 0; i < 10; i++ {
		idx := strconv.Itoa(i)
		lvl := readSmallFile("/sys/devices/system/cpu/cpu0/cache/" + idx + "/level")
		typ := readSmallFile("/sys/devices/system/cpu/cpu0/cache/" + idx + "/type")
		sz := readSmallFile("/sys/devices/system/cpu/cpu0/cache/" + idx + "/size")
		if sz == "" { continue }
		switch lvl + typ {
		case "1Data": l1d = sz
		case "1Instruction": l1i = sz
		case "2Unified", "2Data": l2 = sz
		case "3Unified": l3 = sz
		}
	}

	// CPU usage via /proc/stat
	s1 := readSmallFile("/proc/stat")
	sl1 := strings.Split(s1, "\n")
	f1 := strings.Fields(sl1[0])
	parse := func(f []string) (float64,float64,float64,float64,float64,float64,float64,float64,float64) {
		if len(f) < 5 { return 0,0,0,0,0,0,0,0,0 }
		u,_:=strconv.ParseFloat(f[1],64); n,_:=strconv.ParseFloat(f[2],64); s,_:=strconv.ParseFloat(f[3],64)
		i,_:=strconv.ParseFloat(f[4],64); io:=0.0; ir:=0.0; sir:=0.0; st:=0.0; g:=0.0
		if len(f)>5 { io,_=strconv.ParseFloat(f[5],64) }
		if len(f)>6 { ir,_=strconv.ParseFloat(f[6],64) }
		if len(f)>7 { sir,_=strconv.ParseFloat(f[7],64) }
		if len(f)>8 { st,_=strconv.ParseFloat(f[8],64) }
		if len(f)>9 { g,_=strconv.ParseFloat(f[9],64) }
		return u,n,s,i,io,ir,sir,st,g
	}
	u1,n1,sy1,i1,io1,ir1,sir1,st1,g1 := parse(f1)
	t1 := u1+n1+sy1+i1+io1+ir1+sir1+st1+g1
	time.Sleep(300*time.Millisecond)
	s2 := readSmallFile("/proc/stat")
	f2 := strings.Fields(strings.Split(s2, "\n")[0])
	u2,n2,sy2,i2,io2,ir2,sir2,st2,g2 := parse(f2)
	t2 := u2+n2+sy2+i2+io2+ir2+sir2+st2+g2
	dt := t2-t1
	var usage, pctUser, pctSys, pctIOWait, pctSteal, pctIRQ, pctSIRQ float64
	if dt > 0 {
		usage = 100.0*(dt-(i2-i1))/dt
		pctUser = 100.0*(u2-u1)/dt
		pctSys = 100.0*(sy2-sy1)/dt
		pctIOWait = 100.0*(io2-io1)/dt
		pctSteal = 100.0*(st2-st1)/dt
		pctIRQ = 100.0*(ir2-ir1)/dt
		pctSIRQ = 100.0*(sir2-sir1)/dt
	}
	_=n1; _=n2; _=g1; _=g2

	// Per-core
	var perCore []float64
	sl2 := strings.Split(s2, "\n")
	for _, l1 := range sl1 {
		if !strings.HasPrefix(l1, "cpu") || l1 == "cpu" { continue }
		l2 := ""
		for _, l := range sl2 { if strings.HasPrefix(l, l1[:5]) { l2 = l; break } }
		if l2 == "" { continue }
		ff1 := strings.Fields(l1); ff2 := strings.Fields(l2)
		if len(ff1)<5||len(ff2)<5 { continue }
		ii1,_:=strconv.ParseFloat(ff1[4],64); ii2,_:=strconv.ParseFloat(ff2[4],64)
		var tc1,tc2 float64
		for _,v:=range ff1[1:] { vv,_:=strconv.ParseFloat(v,64); tc1+=vv }
		for _,v:=range ff2[1:] { vv,_:=strconv.ParseFloat(v,64); tc2+=vv }
		dtc:=tc2-tc1
		pct:=0.0
		if dtc>0 { pct=100.0*(dtc-(ii2-ii1))/dtc }
		perCore=append(perCore,pct)
	}

	la := readSmallFile("/proc/loadavg")
	laF := strings.Fields(la)
	var l1v,l5v,l15v float64
	running,totalProcs:=0,0
	if len(laF)>=5 {
		l1v,_=strconv.ParseFloat(laF[0],64); l5v,_=strconv.ParseFloat(laF[1],64); l15v,_=strconv.ParseFloat(laF[2],64)
		parts:=strings.Split(laF[3],"/")
		if len(parts)==2 { running,_=strconv.Atoi(parts[0]); totalProcs,_=strconv.Atoi(parts[1]) }
	}

	var ctx,interrupts,softirqs,forks int64
	d,_:=os.ReadFile("/proc/stat")
	for _,line:=range strings.Split(string(d),"\n") {
		fields:=strings.Fields(line)
		if len(fields)<2 { continue }
		switch fields[0] {
		case "ctxt": ctx,_=strconv.ParseInt(fields[1],10,64)
		case "intr": interrupts,_=strconv.ParseInt(fields[1],10,64)
		case "softirq": softirqs,_=strconv.ParseInt(fields[1],10,64)
		case "processes": forks,_=strconv.ParseInt(fields[1],10,64)
		}
	}
	gov:=readSmallFile("/sys/devices/system/cpu/cpu0/cpufreq/scaling_governor")
	avgFreq:=0.0
	if freqCount>0 { avgFreq=freqSum/float64(freqCount) }
	return CPUSection{
		Model:model,Cores:cores,Threads:threads,Sockets:sockets,
		Microcode:microcode,CacheL1D:l1d,CacheL1I:l1i,CacheL2:l2,CacheL3:l3,
		Usage:usage,PerCore:perCore,
		User:pctUser,System:pctSys,IOWait:pctIOWait,IRQ:pctIRQ,SoftIRQ:pctSIRQ,Steal:pctSteal,
		Load1:l1v,Load5:l5v,Load15:l15v,RunningProcs:running,TotalProcs:totalProcs,
		CtxSwitches:ctx,Interrupts:interrupts,SoftIRQs:softirqs,Forks:forks,
		FreqMHz:avgFreq,BogoMIPS:bogo,Governor:gov,
	}
}

func collectMemory() MemorySection {
	data,_:=os.ReadFile("/proc/meminfo")
	parse:=func(key string) uint64 {
		for _,line:=range strings.Split(string(data),"\n") {
			if !strings.HasPrefix(line,key) { continue }
			fields:=strings.Fields(line)
			if len(fields)>=2 { v,_:=strconv.ParseUint(fields[1],10,64); return v*1024 }
		}
		return 0
	}
	mem:=MemorySection{
		Total:parse("MemTotal:"),Free:parse("MemFree:"),Available:parse("MemAvailable:"),
		Buffers:parse("Buffers:"),Cached:parse("Cached:"),SwapCached:parse("SwapCached:"),
		SwapTotal:parse("SwapTotal:"),SwapFree:parse("SwapFree:"),
		Active:parse("Active:"),Inactive:parse("Inactive:"),
		Dirty:parse("Dirty:"),Writeback:parse("Writeback:"),Mapped:parse("Mapped:"),
		PageTables:parse("PageTable"),SReclaimable:parse("SReclaimable:"),SUnreclaim:parse("SUnreclaim:"),
		DirectMap4K:parse("DirectMap4k:"),DirectMap2M:parse("DirectMap2M:"),
	}
	mem.Used=mem.Total-mem.Available
	if mem.Total>0 { mem.UsedPct=float64(mem.Used)/float64(mem.Total)*100.0 }
	mem.SwapUsed=mem.SwapTotal-mem.SwapFree
	mem.HugePageSize=parse("Hugepagesize:")
	return mem
}

func collectDisks() []DiskSection {
	mnt,_:=os.ReadFile("/proc/mounts")
	seen:=map[string]bool{}
	var disks []DiskSection
	for _,line:=range strings.Split(string(mnt),"\n") {
		f:=strings.Fields(line)
		if len(f)<4 { continue }
		dev,mount,fstype,opts:=f[0],f[1],f[2],f[3]
		if !strings.HasPrefix(dev,"/dev/")||seen[mount] { continue }
		if strings.HasPrefix(mount,"/snap")||strings.HasPrefix(mount,"/var/lib/docker") { continue }
		seen[mount]=true
		var stat syscall.Statfs_t
		if err:=syscall.Statfs(mount,&stat); err!=nil { continue }
		total:=stat.Blocks*uint64(stat.Bsize)
		free:=stat.Bavail*uint64(stat.Bsize)
		used:=total-free
		pct:=0.0
		if total>0 { pct=float64(used)/float64(total)*100.0 }
		inodesPct:=0.0
		if stat.Files>0 { inodesPct=float64(stat.Files-stat.Ffree)/float64(stat.Files)*100.0 }
		devName:=strings.TrimPrefix(dev,"/dev/")
		baseDev:=strings.TrimRight(devName,"0123456789")
		if baseDev=="" { baseDev=devName }
		model:=readSmallFile("/sys/block/"+baseDev+"/device/model")
		serial:=readSmallFile("/sys/block/"+baseDev+"/device/serial")
		disks=append(disks,DiskSection{
			Mount:mount,Device:dev,FSType:fstype,Opts:opts,
			Total:total,Used:used,Free:free,UsedPct:pct,
			Inodes:stat.Files,InodesFree:stat.Ffree,InodePct:inodesPct,
			Model:model,Serial:serial,
		})
	}
	return disks
}

func collectIO() []IOSection {
	data,_:=os.ReadFile("/proc/diskstats")
	var ios []IOSection
	for _,line:=range strings.Split(string(data),"\n") {
		f:=strings.Fields(line)
		if len(f)<14 { continue }
		dev:=f[2]
		if !strings.HasPrefix(dev,"sd")&&!strings.HasPrefix(dev,"nvme")&&!strings.HasPrefix(dev,"vd")&&!strings.HasPrefix(dev,"xvd") { continue }
		reads,_:=strconv.ParseUint(f[3],10,64)
		readSectors,_:=strconv.ParseUint(f[5],10,64)
		readTime,_:=strconv.ParseUint(f[6],10,64)
		writes,_:=strconv.ParseUint(f[7],10,64)
		writeSectors,_:=strconv.ParseUint(f[9],10,64)
		writeTime,_:=strconv.ParseUint(f[10],10,64)
		ioTime,_:=strconv.ParseUint(f[12],10,64)
		weightedTime,_:=strconv.ParseUint(f[13],10,64)
		discards:=uint64(0)
		if len(f)>14 { discards,_=strconv.ParseUint(f[14],10,64) }
		ios=append(ios,IOSection{
			Device:dev,
			Reads:reads,Writes:writes,
			ReadBytes:readSectors*512,WriteBytes:writeSectors*512,
			ReadTime:readTime,WriteTime:writeTime,
			IOTime:ioTime,WeightedTime:weightedTime,
			Discards:discards,
		})
	}
	return ios
}

func collectNetwork() NetworkSection {
	nd,_:=os.ReadFile("/proc/net/dev")
	var ifaces []NetInterface
	for _,line:=range strings.Split(string(nd),"\n")[2:] {
		f:=strings.Fields(line)
		if len(f)<17 { continue }
		name:=strings.TrimRight(f[0],":")
		if name=="lo" { continue }
		rxB,_:=strconv.ParseUint(f[1],10,64); rxP,_:=strconv.ParseUint(f[2],10,64)
		rxE,_:=strconv.ParseUint(f[3],10,64); rxD,_:=strconv.ParseUint(f[4],10,64)
		txB,_:=strconv.ParseUint(f[9],10,64); txP,_:=strconv.ParseUint(f[10],10,64)
		txE,_:=strconv.ParseUint(f[11],10,64); txD,_:=strconv.ParseUint(f[12],10,64)
		multi,_:=strconv.ParseUint(f[7],10,64)
		mac:=readSmallFile("/sys/class/net/"+name+"/address")
		mtu:=readInt("/sys/class/net/"+name+"/mtu")
		state:=readSmallFile("/sys/class/net/"+name+"/operstate")
		speed:="N/A"
		if sb,err:=os.ReadFile("/sys/class/net/"+name+"/speed"); err==nil {
			s:=strings.TrimSpace(string(sb))
			if s!=""&&s!="-1" { speed=s+" Mbps" }
		}
		duplex:=readSmallFile("/sys/class/net/"+name+"/duplex")
		ifaces=append(ifaces,NetInterface{
			Name:name,MAC:mac,MTU:mtu,Speed:speed,Duplex:duplex,State:state,
			RxBytes:rxB,RxPackets:rxP,RxErrors:rxE,RxDrop:rxD,
			TxBytes:txB,TxPackets:txP,TxErrors:txE,TxDrop:txD,Multicast:multi,
		})
	}

	// TCP & UDP from /proc/net/snmp
	snmp,_:=os.ReadFile("/proc/net/snmp")
	lines:=strings.Split(string(snmp),"\n")
	tcp:=TCPStats{}; udp:=UDPStats{}
	for i,line:=range lines {
		if strings.HasPrefix(line,"Tcp:") {
			headers:=strings.Fields(strings.TrimPrefix(line,"Tcp:"))
			if i+1>=len(lines) { continue }
			values:=strings.Fields(strings.TrimPrefix(lines[i+1],"Tcp:"))
			for j,h:=range headers {
				if j>=len(values) { break }
				v,_:=strconv.ParseUint(values[j],10,64)
				switch h {
				case "ActiveOpens": tcp.ActiveOpens=v
				case "PassiveOpens": tcp.PassiveOpens=v
				case "InSegs": tcp.InSegs=v
				case "OutSegs": tcp.OutSegs=v
				case "RetransSegs": tcp.RetransSegs=v
				case "CurrEstab": tcp.CurrEstab=v
				}
			}
		}
		if strings.HasPrefix(line,"Udp:") {
			headers:=strings.Fields(strings.TrimPrefix(line,"Udp:"))
			if i+1>=len(lines) { continue }
			values:=strings.Fields(strings.TrimPrefix(lines[i+1],"Udp:"))
			for j,h:=range headers {
				if j>=len(values) { break }
				v,_:=strconv.ParseUint(values[j],10,64)
				switch h {
				case "InDatagrams": udp.InDatagrams=v
				case "OutDatagrams": udp.OutDatagrams=v
				case "InErrors": udp.InErrors=v
				case "NoPorts": udp.NoPorts=v
				case "RcvbufErrors": udp.RcvbufErrors=v
				case "SndbufErrors": udp.SndbufErrors=v
				}
			}
		}
	}
	if tcp.InSegs>0 { tcp.RetransPct=float64(tcp.RetransSegs)/float64(tcp.InSegs)*100.0 }

	// TCP state counts
	var timeWait,estab,closeWait,listen int
	tcpData,_:=os.ReadFile("/proc/net/tcp")
	for _,line:=range strings.Split(string(tcpData),"\n")[1:] {
		f:=strings.Fields(line)
		if len(f)<4 { continue }
		st,_:=strconv.ParseInt(f[3],16,32)
		switch st {
		case 0x01: estab++
		case 0x04: // finwait1
		case 0x05: // finwait2
		case 0x06: timeWait++
		case 0x08: closeWait++
		case 0x0A: listen++
		}
	}
	tcp.TimeWait=timeWait; tcp.Established=estab; tcp.CloseWait=closeWait; tcp.Listening=listen

	// Route & ARP count
	rt,_:=os.ReadFile("/proc/net/route")
	rc:=len(strings.Split(strings.TrimSpace(string(rt)),"\n"))-1
	if rc<0 { rc=0 }
	arp,_:=os.ReadFile("/proc/net/arp")
	ac:=len(strings.Split(strings.TrimSpace(string(arp)),"\n"))-1
	if ac<0 { ac=0 }

	// DNS
	var dns []string
	rd,_:=os.ReadFile("/etc/resolv.conf")
	for _,line:=range strings.Split(string(rd),"\n") {
		if strings.HasPrefix(line,"nameserver") {
			parts:=strings.Fields(line)
			if len(parts)>=2 { dns=append(dns,parts[1]) }
		}
	}

	return NetworkSection{
		Interfaces:ifaces,TCP:tcp,UDP:udp,
		RouteCount:rc,ARPCount:ac,DNS:dns,
	}
}

func collectProcs() ([]ProcSection,ProcSummary) {
	entries,_:=os.ReadDir("/proc")
	memTotal:=float64(readUint("/proc/meminfo"))*1024.0
	var procs []ProcSection
	ps:=ProcSummary{}
	maxPID:=readInt("/proc/sys/kernel/pid_max")
	totalThreads:=0
	totalFD:=0
	var zom,run,slep int

	for _,e:=range entries {
		if !e.IsDir() { continue }
		pid,err:=strconv.Atoi(e.Name())
		if err!=nil { continue }
		stat,err:=os.ReadFile(fmt.Sprintf("/proc/%d/stat",pid))
		if err!=nil { continue }
		s:=string(stat)
		op:=strings.Index(s,"("); cp:=strings.LastIndex(s,")")
		if op==-1||cp==-1 { continue }
		name:=s[op+1:cp]
		rest:=strings.Fields(s[cp+2:])
		if len(rest)<20 { continue }
		state:=rest[0]
		utime,_:=strconv.ParseFloat(rest[11],64)
		stime,_:=strconv.ParseFloat(rest[12],64)
		threads,_:=strconv.Atoi(rest[17])
		nice,_:=strconv.Atoi(rest[16])
		totalThreads+=threads
		uptime:=readFloat("/proc/uptime")
		if uptime<=0 { uptime=1 }
		cpuPct:=((utime+stime)/100.0)/uptime*100.0

		rssMB:=0.0; vszMB:=0.0
		if statm,err:=os.ReadFile(fmt.Sprintf("/proc/%d/statm",pid)); err==nil {
			sf:=strings.Fields(string(statm))
			if len(sf)>=2 {
				vsz,_:=strconv.ParseUint(sf[0],10,64)
				rss,_:=strconv.ParseUint(sf[1],10,64)
				vszMB=float64(vsz)*4.0/1024.0
				rssMB=float64(rss)*4.0/1024.0
			}
		}
		fdCount:=0
		if fdDir,err:=os.ReadDir(fmt.Sprintf("/proc/%d/fd",pid)); err==nil { fdCount=len(fdDir); totalFD+=fdCount }
		memPct:=0.0
		if memTotal>0 { memPct=(rssMB*1024.0*1024.0)/memTotal*100.0 }

		ps.Total++
		switch state {
		case "R": run++
		case "S","D": slep++
		case "Z": zom++
		}
		if cpuPct<0.001&&rssMB<0.5&&threads<=1 { continue }
		procs=append(procs,ProcSection{
			PID:pid,Name:name,State:state,
			CPU_Pct:cpuPct,MemPct:memPct,RSS_MB:rssMB,VSZ_MB:vszMB,
			Threads:threads,FDCount:fdCount,Nice:nice,
		})
	}
	for i:=0;i<len(procs);i++ {
		for j:=i+1;j<len(procs);j++ {
			if procs[j].CPU_Pct>procs[i].CPU_Pct { procs[i],procs[j]=procs[j],procs[i] }
		}
	}
	if len(procs)>50 { procs=procs[:50] }
	ps.Running=run; ps.Sleeping=slep; ps.Zombie=zom
	ps.MaxPID=maxPID; ps.Threads=totalThreads
	return procs,ps
}

func collectSockets() SocketSection {
	ports:=[]PortInfo{}
	cons:=map[string]int{}
	// TCP listen
	tcpD,_:=os.ReadFile("/proc/net/tcp")
	for _,line:=range strings.Split(string(tcpD),"\n")[1:] {
		f:=strings.Fields(line)
		if len(f)<4 { continue }
		st,_:=strconv.ParseInt(f[3],16,32)
		addr:=strings.Split(f[1],":")
		if len(addr)<2 { continue }
		p,_:=strconv.ParseInt(addr[len(addr)-1],16,32)
		if p>0&&p<65536&&st==0x0A {
			ports=append(ports,PortInfo{Port:int(p),Protocol:"tcp",Process:"?",State:"LISTEN"})
		}
		stateName:=""
		switch st {
		case 0x01: stateName="ESTABLISHED"
		case 0x02: stateName="SYN_SENT"
		case 0x03: stateName="SYN_RECV"
		case 0x04: stateName="FIN_WAIT1"
		case 0x05: stateName="FIN_WAIT2"
		case 0x06: stateName="TIME_WAIT"
		case 0x08: stateName="CLOSE_WAIT"
		case 0x0A: stateName="LISTEN"
		}
		if stateName!="" { cons[stateName]++ }
	}
	// TCP6 listen
	tcp6D,_:=os.ReadFile("/proc/net/tcp6")
	for _,line:=range strings.Split(string(tcp6D),"\n")[1:] {
		f:=strings.Fields(line)
		if len(f)<4||f[3]!="0A" { continue }
		addr:=strings.Split(f[1],":")
		if len(addr)<2 { continue }
		p,_:=strconv.ParseInt(addr[len(addr)-1],16,32)
		if p>0&&p<65536 { ports=append(ports,PortInfo{Port:int(p),Protocol:"tcp6",State:"LISTEN"}) }
	}
	// UDP listen
	udpD,_:=os.ReadFile("/proc/net/udp")
	for _,line:=range strings.Split(string(udpD),"\n")[1:] {
		f:=strings.Fields(line)
		if len(f)<4||f[3]!="07" { continue }
		addr:=strings.Split(f[1],":")
		if len(addr)<2 { continue }
		p,_:=strconv.ParseInt(addr[len(addr)-1],16,32)
		if p>0&&p<65536 { ports=append(ports,PortInfo{Port:int(p),Protocol:"udp",State:"LISTEN"}) }
	}
	unix,err:=os.ReadFile("/proc/net/unix")
	unixCount:=0
	if err==nil { unixCount=len(strings.Split(strings.TrimSpace(string(unix)),"\n"))-1 }
	if unixCount<0 { unixCount=0 }
	return SocketSection{ListenPorts:ports,ConnsByState:cons,UnixSockets:unixCount}
}

func collectSensors() SensorSection {
	sec:=SensorSection{CPU_Temp:"N/A"}
	for i:=0;i<20;i++ {
		v:=readFloat(fmt.Sprintf("/sys/class/thermal/thermal_zone%d/temp",i))
		if v>0&&v<150000 { sec.CPU_Temp=fmt.Sprintf("%.1fC",v/1000.0); sec.CPU_Temp_C=v/1000.0; break }
	}
	for i:=0;i<128;i++ {
		v:=readFloat(fmt.Sprintf("/sys/devices/platform/coretemp.0/hwmon/hwmon%d/temp%d_input",1,i+1))
		if v>0&&v<150000 { sec.CoreTemps=append(sec.CoreTemps,v/1000.0) }
	}
	return sec
}

func collectKernel() KernelSection {
	ks:=KernelSection{
		RandomEntropy:readInt("/proc/sys/kernel/random/entropy_avail"),
		MaxPID:readInt("/proc/sys/kernel/pid_max"),
		Hostname:readSmallFile("/proc/sys/kernel/hostname"),
	}
	modD,_:=os.ReadFile("/proc/modules")
	for _,line:=range strings.Split(string(modD),"\n") {
		f:=strings.Fields(line)
		if len(f)>=1 { ks.Modules=append(ks.Modules,f[0]) }
	}
	fnr,_:=os.ReadFile("/proc/sys/fs/file-nr")
	fnrF:=strings.Fields(string(fnr))
	if len(fnrF)>=2 {
		ks.OpenFiles,_=strconv.ParseUint(fnrF[0],10,64)
		ks.MaxFiles,_=strconv.ParseUint(fnrF[1],10,64)
	}
	return ks
}

func collectSecurity() SecuritySection {
	sec:=SecuritySection{SELinux:"disabled",AppArmor:"disabled"}
	sel:=readSmallFile("/sys/fs/selinux/enforce")
	if sel=="1" { sec.SELinux="enforcing" } else if sel=="0" { sec.SELinux="permissive" }
	if _,err:=os.Stat("/sys/module/apparmor"); err==nil { sec.AppArmor="enabled" }
	rules,_:=os.ReadFile("/proc/net/ip_tables_names")
	if rules!=nil { sec.FirewallRules=len(strings.Split(strings.TrimSpace(string(rules)),"\n")) }
	return sec
}

func collectUsers() UserSection {
	return UserSection{}
}

func collectBoot() BootSection {
	return BootSection{
		BootID:readFirstField("/proc/sys/kernel/random/boot_id"),
		KernelCmd:readSmallFile("/proc/cmdline"),
	}
}

func collect() SysInfo {
	procs,ps:=collectProcs()
	return SysInfo{
		System:collectSystem(),CPU:collectCPU(),Memory:collectMemory(),
		Disks:collectDisks(),IO:collectIO(),Network:collectNetwork(),
		Procs:procs,ProcSum:ps,Sockets:collectSockets(),
		Sensors:collectSensors(),Kernel:collectKernel(),
		Security:collectSecurity(),Boot:collectBoot(),
		Timestamp:time.Now().Format(time.RFC3339),
	}
}

// ========================================
// HTTP
// ========================================

func apiHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type","application/json")
	w.Header().Set("Access-Control-Allow-Origin","*")
	json.NewEncoder(w).Encode(collect())
}

func indexHandler(w http.ResponseWriter, r *http.Request) {
	data,err:=staticFiles.ReadFile("static/index.html")
	if err!=nil { http.Error(w,"not found",404); return }
	w.Header().Set("Content-Type","text/html; charset=utf-8")
	w.Write(data)
}

func main() {
	port:="9090"
	if len(os.Args)>1 { port=os.Args[1] }
	mux:=http.NewServeMux()
	mux.HandleFunc("/",indexHandler)
	mux.HandleFunc("/api/sysinfo",apiHandler)
	fmt.Printf("\n  📊 dashd v0.2  —  Full System Dashboard\n")
	fmt.Printf("  🌐  http://0.0.0.0:%s\n",port)
	ifaces,_:=net.Interfaces()
	for _,iface:=range ifaces {
		if strings.Contains(iface.Name,"tailscale") {
			addrs,_:=iface.Addrs()
			for _,a:=range addrs {
				if ip,ok:=a.(*net.IPNet); ok&&ip.IP.To4()!=nil {
					fmt.Printf("  🔒  Tailscale: http://%s:%s\n",ip.IP.String(),port)
				}
			}
		}
	}
	fmt.Println()
	log.Fatal(http.ListenAndServe(":"+port,mux))
}
