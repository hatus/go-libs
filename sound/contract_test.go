package sound

import (
	"errors"
	"strconv"
	"testing"
	"time"
)

func TestVolumeIsClamped(t *testing.T) {
	cases := []struct{ volume, want int }{
		{volume: -5, want: 0},
		{volume: SystemVolume, want: SystemVolume},
		{volume: 0, want: 0},
		{volume: 50, want: 50},
		{volume: 100, want: 100},
		{volume: 101, want: 100},
	}
	for _, test := range cases {
		t.Run(strconv.Itoa(test.volume), func(t *testing.T) {
			if got := New(Options{Volume: test.volume}).volume; got != test.want {
				t.Errorf("New: volume = %d, quero %d", got, test.want)
			}
			player := New(Options{Volume: 30})
			player.SetVolume(test.volume)
			if got := player.volume; got != test.want {
				t.Errorf("SetVolume: volume = %d, quero %d", got, test.want)
			}
		})
	}
}

func TestEmptyDirRingsTheBell(t *testing.T) {
	bells := 0
	player := newPlayer(Options{Volume: 50, Beep: func() { bells++ }}, deps{
		goos:     "linux",
		lookPath: func(name string) (string, error) { return name, nil },
		start: func([]string) (process, error) {
			t.Error("o player não deveria abrir")
			return finished(nil), nil
		},
	})
	player.Play("a")
	if bells != 1 {
		t.Errorf("sinos = %d, quero 1", bells)
	}
}

func TestPlayWithoutCallbacks(t *testing.T) {
	broken := errors.New("quebrado")
	start := func(err error) func([]string) (process, error) {
		return func([]string) (process, error) {
			if err != nil {
				return nil, err
			}
			return finished(broken), nil
		}
	}
	withFiles := newRig(t, rigOptions{}).dir
	cases := []struct {
		name  string
		dir   string
		start func([]string) (process, error)
	}{
		{name: "sem diretório", start: start(nil)},
		{name: "arquivo ausente", dir: t.TempDir(), start: start(nil)},
		{name: "player não abre", dir: withFiles, start: start(broken)},
		{name: "player abre e falha", dir: withFiles, start: start(nil)},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			player := newPlayer(Options{Dir: test.dir, Volume: 50}, deps{
				goos:     "linux",
				lookPath: func(name string) (string, error) { return name, nil },
				start:    test.start,
			})
			player.Play("a")
			player.Finish(time.Second)
			player.Play("a")
		})
	}
}
