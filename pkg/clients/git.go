package clients

import (
	"fmt"
	"io/ioutil"
	"os/exec"
)

type Git struct {
	Path string
}

var GitInstance = Git{
	Path: "git",
}

func (g *Git) Clone(URL, dir string) error {
	return g.call(exec.Command(g.Path, "clone", URL, dir))
}

func (g *Git) RemoteAdd(name, URL string) error {
	return g.call(exec.Command(g.Path, "remote", "add", name, URL))
}

func (g *Git) Push(remote, branch string) error {
	return g.call(exec.Command(g.Path, "push", "-u", remote, branch))
}

func (g *Git) call(cmd *exec.Cmd) error {
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return fmt.Errorf("cannot create stderr pipe for command '%v', with error: '%v", cmd, err)
	}

	err = cmd.Start()
	if err != nil {
		return fmt.Errorf("run '%v' with error: '%v'", cmd, err)
	}

	data, err := ioutil.ReadAll(stderr)
	if err != nil {
		return fmt.Errorf("cannot read data from stderr for command '%v', with error: '%v'", cmd, err)
	}

	err = cmd.Wait()
	if err != nil {
		return fmt.Errorf("run '%v' with error: '%v', stderr: '%v'", cmd, err, string(data))
	}
	return nil
}
