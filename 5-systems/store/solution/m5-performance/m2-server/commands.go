package server

import (
	"errors"
	"math"
	"strconv"
	"strings"
	"time"

	core "golang-interview/5-systems/store/m1-core"
)

// maxRange limits how many items one RANGE returns.
const maxRange = 1000

type command struct {
	min, max int // number of arguments, without the name; max < 0 means no limit
	run      func(c *conn, args []string)
}

var commands = map[string]command{
	"PING":    {0, 1, ping},
	"ECHO":    {1, 1, func(c *conn, args []string) { c.w.bulk(args[0]) }},
	"GET":     {1, 1, get},
	"SET":     {2, 4, set},
	"DEL":     {1, -1, del},
	"CAS":     {3, 3, cas},
	"PTTL":    {1, 1, pttl},
	"RANGE":   {3, 3, scan},
	"DBSIZE":  {0, 0, func(c *conn, _ []string) { c.w.int(int64(c.srv.backend.Len())) }},
	"COMMAND": {0, -1, func(c *conn, _ []string) { c.w.array(0) }}, // redis-cli asks at its start
}

// execute runs one command and writes its reply. It returns false if the client wants to go.
func (c *conn) execute(args []string) bool {
	name := strings.ToUpper(args[0])
	args = args[1:]
	if name != "SET" || len(c.unsettled) == maxUnsettled || c.unsettledBytes > c.srv.cfg.MaxCommand {
		c.settle()
	}
	if name == "QUIT" {
		c.w.simple("OK")
		return false
	}
	cmd, ok := commands[name]
	switch {
	case !ok:
		c.w.error("unknown command '%.64s'", name)
	case len(args) < cmd.min || cmd.max >= 0 && len(args) > cmd.max:
		c.settle()
		c.w.error("wrong number of arguments for '%s' command", strings.ToLower(name))
	default:
		cmd.run(c, args)
	}
	return true
}

func ping(c *conn, args []string) {
	if len(args) == 1 {
		c.w.bulk(args[0])
		return
	}
	c.w.simple("PONG")
}

func get(c *conn, args []string) {
	it, ok := c.srv.backend.Get(args[0])
	if !ok {
		c.w.null()
		return
	}
	c.w.bulk(it.Value)
}

func set(c *conn, args []string) {
	it, err := parseSet(args)
	if err != nil {
		c.settle()
		c.w.error("%v", err)
		return
	}
	if b, ok := c.srv.backend.(setLater); ok {
		c.unsettled = append(c.unsettled, b.SetLater(args[0], it))
		c.unsettledBytes += len(args[0]) + len(it.Value)
		return
	}
	if err := c.srv.backend.Set(args[0], it); err != nil {
		c.w.error("%v", err)
		return
	}
	c.w.simple("OK")
}

func parseSet(args []string) (core.Item, error) {
	it := core.Item{Value: args[1]}
	if len(args) > 2 {
		var unit time.Duration
		switch strings.ToUpper(args[2]) {
		case "EX":
			unit = time.Second
		case "PX":
			unit = time.Millisecond
		}
		if unit == 0 || len(args) != 4 {
			return it, errors.New("syntax error")
		}
		n, err := strconv.ParseInt(args[3], 10, 64)
		if err != nil || n <= 0 || n > math.MaxInt64/int64(unit) {
			return it, errors.New("invalid expire time in 'set' command")
		}
		it.Expires = time.Now().Add(time.Duration(n) * unit)
	}
	return it, nil
}

func del(c *conn, args []string) {
	var n int64
	for _, key := range args {
		ok, err := c.srv.backend.Delete(key)
		if err != nil {
			c.w.error("after %d keys: %v", n, err)
			return
		}
		if ok {
			n++
		}
	}
	c.w.int(n)
}

func cas(c *conn, args []string) {
	ok, err := c.srv.backend.CompareAndSwap(args[0], args[1], args[2])
	switch {
	case err != nil:
		c.w.error("%v", err)
	case ok:
		c.w.int(1)
	default:
		c.w.int(0)
	}
}

func pttl(c *conn, args []string) {
	it, ok := c.srv.backend.Get(args[0])
	switch {
	case !ok:
		c.w.int(-2)
	case it.Expires.IsZero():
		c.w.int(-1)
	default:
		c.w.int(max(0, time.Until(it.Expires).Milliseconds()))
	}
}

func scan(c *conn, args []string) {
	limit, err := strconv.Atoi(args[2])
	if err != nil || limit < 0 {
		c.w.error("value is not an integer or out of range")
		return
	}
	// The number of items comes first in the reply, so they have to be found before anything
	// is sent. The strings are not copied, but a slow client keeps them in memory.
	limit = min(limit, maxRange)
	var items []string
	size := 0
	for key, it := range c.srv.backend.Range(args[0], args[1]) {
		size += len(key) + len(it.Value)
		if len(items) == 2*limit || len(items) > 0 && size > c.srv.cfg.MaxCommand {
			break
		}
		items = append(items, key, it.Value)
	}
	c.w.array(len(items))
	for _, s := range items {
		c.w.bulk(s)
	}
}
