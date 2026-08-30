package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	"os/exec"
	"regexp"
	"testing"
	"time"
)

type Container struct {
	ID   string
	Host string // IP:Port
	Port string
}

type ContainerConfig struct {
	Image          string
	Port           string
	Env            map[string]string
	MinutesTimeOut int
}

func StartContainer(
	t *testing.T,
	cfg ContainerConfig,
	healthCheckCallback func(id string) bool,
	args ...string,
) *Container {
	createdEnv := createEnv(cfg.Env)
	arg := make([]string, 0, 4+len(createdEnv)+len(args))
	arg = append(arg, "run", "-P", "-d")
	arg = append(arg, createdEnv...)
	arg = append(arg, args...)
	arg = append(arg, cfg.Image)

	cmd := exec.Command("docker", arg...) //nolint:gosec // for tests
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		t.Fatalf("could not start container %s: %v", cfg.Image, err)
	}

	id := out.String()[:12]

	cmd = exec.Command("docker", "inspect", id) //nolint // possible on tests
	out.Reset()
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		t.Fatalf("could not inspect container %s: %v", id, err)
	}

	var doc []map[string]any
	if err := json.Unmarshal(out.Bytes(), &doc); err != nil {
		t.Fatalf("could not decode json: %v", err)
	}
	ip, randPort := extractIPPort(t, id, doc, cfg.Port)

	c := Container{
		ID:   id,
		Host: net.JoinHostPort(ip, randPort),
		Port: randPort,
	}

	t.Logf("Image:       %s", cfg.Image)
	t.Logf("ContainerID: %s", c.ID)
	t.Logf("Host:        %s", c.Host)

	if healthCheckCallback == nil {
		return &c
	}

	if cfg.MinutesTimeOut == 0 {
		cfg.MinutesTimeOut = 1
	}

	ctxTO, cancelTO := context.WithTimeout(
		context.Background(),
		time.Duration(cfg.MinutesTimeOut)*time.Minute,
	)

	defer cancelTO()
	for {
		select {
		case <-ctxTO.Done():
			StopContainer(t, id)
			t.Fatal("timeout of container healthcheck. Check your callback or increase timeout")
		default:
		}

		if healthCheckCallback(id) {
			break
		}

		time.Sleep(1 * time.Second)
	}

	return &c
}

func createEnv(env map[string]string) []string {
	args := make([]string, 0, 2*len(env))
	for key, value := range env {
		args = append(args, "-e", key+"="+value)
	}

	return args
}

func StopContainer(t *testing.T, id string) {
	if err := exec.Command("docker", "stop", id).Run(); err != nil { //nolint:gosec // for tests
		t.Fatalf("could not stop container: %v", err)
	}
	t.Log("Stopped:", id)

	if err := exec.Command("docker", "rm", id, "-v").Run(); err != nil { //nolint:gosec // for tests
		t.Fatalf("could not remove container: %v", err)
	}
	t.Log("Removed:", id)
}

func DumpContainerLogs(t *testing.T, id string) string {
	out, err := exec.Command("docker", "logs", id).CombinedOutput() //nolint:gosec // for tests
	if err != nil {
		t.Fatalf("could not log container: %v", err)
	}

	return string(out)
}

func SearchInLogs(t *testing.T, id, regex string) bool {
	match, err := regexp.MatchString(regex, DumpContainerLogs(t, id))
	if err != nil {
		t.Fatalf("logs serach: %v", err)
	}

	return match
}

func extractIPPort(t *testing.T, id string, doc []map[string]any, port string) (hostIP, hostPort string) {
	nw, exists := doc[0]["NetworkSettings"]
	if !exists {
		StopContainer(t, id)
		t.Fatal("could not get network settings")
	}
	ports, exists := nw.(map[string]any)["Ports"] //nolint // possible panic in test
	if !exists {
		StopContainer(t, id)
		t.Fatal("could not get network ports settings")
	}
	tcp, exists := ports.(map[string]any)[port+"/tcp"] //nolint // possible panic in test
	if !exists {
		StopContainer(t, id)
		t.Fatal("could not get network ports/tcp settings")
	}
	list, exists := tcp.([]any)
	if !exists {
		StopContainer(t, id)
		t.Fatal("could not get network ports/tcp list settings")
	}
	data, exists := list[0].(map[string]any)
	if !exists {
		StopContainer(t, id)
		t.Fatal("could not get network ports/tcp list data")
	}

	return data["HostIp"].(string), data["HostPort"].(string) //nolint // panic is ok in tests
}
