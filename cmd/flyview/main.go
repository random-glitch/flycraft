package main

import (
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

const defaultNeurons = 138639

type options struct {
	path    string
	listen  string
	names   string
	public  bool
	neurons int
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	opts, err := parseArgs(args)
	if err != nil {
		fmt.Fprintln(stderr, err)
		fmt.Fprintln(stderr, "usage: flyview FILE [-listen 127.0.0.1:8900] [-names NAMES.json] [-public] [-neurons N]")
		return 2
	}
	if err := validateListen(opts.listen, opts.public); err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	view, err := loadView(opts.path, opts.names, opts.neurons)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	listener, err := net.Listen("tcp", opts.listen)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	server := &http.Server{Handler: newHandler(view), ReadHeaderTimeout: 5 * time.Second}
	fmt.Fprintf(stdout, "flyview listening on %s\n", listener.Addr())
	err = server.Serve(listener)
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}

func parseArgs(args []string) (options, error) {
	opts := options{listen: "127.0.0.1:8900", neurons: defaultNeurons}
	positional := false
	for index := 0; index < len(args); index++ {
		argument := args[index]
		if argument == "--" {
			for _, value := range args[index+1:] {
				if opts.path != "" {
					return opts, fmt.Errorf("unexpected argument %q", value)
				}
				opts.path = value
				positional = true
			}
			break
		}
		name, value, hasValue := strings.Cut(argument, "=")
		takeValue := func() (string, error) {
			if hasValue {
				return value, nil
			}
			if index+1 >= len(args) {
				return "", fmt.Errorf("%s needs a value", name)
			}
			index++
			return args[index], nil
		}
		switch name {
		case "-listen", "--listen":
			parsed, err := takeValue()
			if err != nil {
				return opts, err
			}
			if parsed == "" {
				return opts, fmt.Errorf("%s needs a non-empty value", name)
			}
			opts.listen = parsed
		case "-names", "--names":
			parsed, err := takeValue()
			if err != nil {
				return opts, err
			}
			if parsed == "" {
				return opts, fmt.Errorf("%s needs a non-empty value", name)
			}
			opts.names = parsed
		case "-neurons", "--neurons":
			parsed, err := takeValue()
			if err != nil {
				return opts, err
			}
			neurons, err := strconv.Atoi(parsed)
			if err != nil || neurons <= 0 {
				return opts, fmt.Errorf("-neurons must be a positive integer, got %q", parsed)
			}
			opts.neurons = neurons
		case "-public", "--public":
			if hasValue {
				public, err := strconv.ParseBool(value)
				if err != nil {
					return opts, fmt.Errorf("-public must be a boolean")
				}
				opts.public = public
			} else {
				opts.public = true
			}
		case "-h", "--help":
			return opts, fmt.Errorf("usage: flyview FILE [-listen 127.0.0.1:8900] [-names NAMES.json] [-public] [-neurons N]")
		default:
			if strings.HasPrefix(argument, "-") {
				return opts, fmt.Errorf("unknown option %q", argument)
			}
			if opts.path != "" || positional {
				return opts, fmt.Errorf("unexpected argument %q", argument)
			}
			opts.path = argument
			positional = true
		}
	}
	if opts.path == "" {
		return opts, fmt.Errorf("a recording FILE is required")
	}
	return opts, nil
}

func validateListen(address string, public bool) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return fmt.Errorf("invalid listen address %q: %w", address, err)
	}
	if public {
		return nil
	}
	if strings.EqualFold(host, "localhost") {
		return nil
	}
	ip := net.ParseIP(host)
	if ip != nil && ip.IsLoopback() {
		return nil
	}
	return fmt.Errorf("refusing to listen on %q; use -public to allow a non-loopback address", address)
}
