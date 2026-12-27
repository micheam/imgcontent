package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync/atomic"
	"testing"
	"time"

	"github.com/urfave/cli"
)

func TestRemoveCmd(t *testing.T) {
	const prefix = "https://storage.googleapis.com/images/"
	const target = prefix + "2026/11/12/010203.%E7%8C%AB+100%25.jpg"
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete || r.URL.Path != "/storage/v1/b/images/o/2026/11/12/010203.猫+100%.jpg" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL)
		}
		if requests.Add(1) == 1 {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()
	t.Setenv("STORAGE_EMULATOR_HOST", server.URL)
	t.Setenv("IMGCONTENT_GCS_CREDENTIALS", "")
	t.Setenv("GOOGLE_APPLICATION_CREDENTIALS", "")
	t.Setenv("IMGCONTENT_GCS_BUCKET", "images")

	app := cli.NewApp()
	app.Commands = []cli.Command{removeCmd}
	run := func(args ...string) error {
		return app.Run(append([]string{"imgcontent", "remove"}, args...))
	}
	for _, args := range [][]string{
		{"--yes"}, {target}, {"--yes", target, target},
		{"--yes", "https://storage.googleapis.com/other/2026/11/12/010203.cat.jpg"},
		{"--yes", prefix + "unrelated.txt"}, {"--yes", target + "?generation=1"},
		{"--yes", target + "#fragment"}, {"--yes", target + "%2Fother"},
	} {
		if err := run(args...); err == nil {
			t.Errorf("expected rejection for %v", args)
		}
	}
	if requests.Load() != 0 {
		t.Fatal("invalid input sent a storage request")
	}
	if err := run("--yes", target); err != nil {
		t.Fatal(err)
	}
	if err := run("--yes", target); err == nil {
		t.Fatal("missing object error was lost")
	}
	if requests.Load() != 2 {
		t.Errorf("got %d requests, want 2", requests.Load())
	}
}

func TestDefaultContentPathBuilder_Build(t *testing.T) {

	basetime, _ := time.Parse("2006-01-02 03:04:05", "2014-10-27 11:12:13")

	type args struct {
		ctx      context.Context
		filename Filename
	}
	tests := []struct {
		name     string
		c        ConsoleContentPathBuilder
		args     args
		wantPath ContentPath
		wantErr  bool
	}{
		{
			name:     "return path with time prefix and filename",
			c:        ConsoleContentPathBuilder{BaseTime: &basetime},
			args:     args{ctx: context.TODO(), filename: Filename{Value: "filename.png", Valid: true}},
			wantPath: ContentPath("2014/10/27/111213.filename.png"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotPath, err := tt.c.Build(tt.args.ctx, tt.args.filename)
			if (err != nil) != tt.wantErr {
				t.Errorf("DefaultContentPathBuilder.Build() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(gotPath, tt.wantPath) {
				t.Errorf("DefaultContentPathBuilder.Build() = %v, want %v", gotPath, tt.wantPath)
			}
		})
	}
}
