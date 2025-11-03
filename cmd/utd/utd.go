package main

import (
	"fmt"
	// "log/slog"
	"os"
	// "os/signal"
	"path/filepath"
	// "strings"
	// "syscall"

	"github.com/peterh/liner"

	// "github.com/avalanche-pwn/utd/pkg/cmdline"
	"github.com/avalanche-pwn/utd/pkg/console"
	// "github.com/avalanche-pwn/utd/pkg/srv"
)

var (
	history_fn = filepath.Join(os.TempDir(), ".liner_example_history")
	names      = []string{"john", "james", "mary", "nancy"}
)

func main() {
	line := liner.NewLiner()
	defer line.Close()

	line.SetCtrlCAborts(true)

	line.SetCompleter(func(line string) (c []string) {

		test := console.And(console.Literal{"dupa"}, console.Literal{"dupa2"})
		test2 := console.And(console.Literal{"dupa"}, console.Literal{"dup"})
		test3 := console.And(console.Literal{"du"}, console.Or(console.Literal{"asdf"}, console.Literal{"pizza"}))
		test4 := console.And(console.Or(console.Literal{"run"}, console.Literal{"rtest"}), console.Literal{"dupa"})
		combined := console.Or(test, test2, test3, test4)

		t, _ := combined.Parse(line)
		for i := 0; i < len(t.Excepted); i++ {
			c = append(c, line + t.Excepted[i])
		}
		return
	})

	if f, err := os.Open(history_fn); err == nil {
		line.ReadHistory(f)
		f.Close()
	}

	if name, err := line.Prompt("utd> "); err == nil {
		fmt.Print("Got: ", name)
		line.AppendHistory(name)
	} else if err == liner.ErrPromptAborted {
		fmt.Print("Aborted")
	} else {
		fmt.Print("Error reading line: ", err)
	}

	if f, err := os.Create(history_fn); err != nil {
		fmt.Print("Error writing history file: ", err)
	} else {
		line.WriteHistory(f)
		f.Close()
	}
}

// func main() {
// 	sigs := make(chan os.Signal, 1)
// 	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)
//
// 	var pf cmdline.Flags
// 	pf.ParseFlags()
//
// 	if pf.Debug {
// 		slog.SetLogLoggerLevel(slog.LevelDebug)
// 	}
//
// 	test := console.And(console.Literal{"dupa"}, console.Literal{"dupa2"})
// 	test2 := console.And(console.Literal{"dupa"}, console.Literal{"dup"})
// 	test3 := console.And(console.Literal{"du"}, console.Or(console.Literal{"asdf"}, console.Literal{"pizza"}))
// 	combined := console.Or(test, test2, test3)
//
// 	t, _:= combined.Parse("du a")
// 	println(t.State)
// 	for i:= 0; i<len(t.Excepted); i++ {
// 		println(t.Excepted[i])
// 	}
//
// 	var client srv.ClientSrv
// 	err := client.Initialize(fmt.Sprintf("%s:%d", pf.Host, pf.Port))
// 	if err != nil {
// 		fmt.Println("Couldn't connect")
// 		return
// 	}
// 	defer client.Close()
//
// 	client.InitializeDAP()
// 	client.Serve()
// 	select {
// 	case <-sigs:
// 		return
// 	case <-client.Wait():
// 		return
// 	}
// }
