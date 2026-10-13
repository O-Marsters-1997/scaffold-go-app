package server

import "github.com/O-Marsters-1997/demo/internal/web"

func init() {
	mounts = append(mounts, web.Mount)
}
