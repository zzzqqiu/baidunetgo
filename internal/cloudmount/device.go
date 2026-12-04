package cloudmount

import "context"

// Local is where the operating system mounted the cloud drive.
type Local struct {
	Display string // drive letter or volume name shown in the app
	Path    string // folder or mount path, when it has one
	URL     string // the local WebDAV address
}

// TargetName is where the mounted drive appears on this system.
func TargetName() string { return targetName }

// Attach asks the operating system to make url appear as a local drive or
// mounted folder.
func Attach(ctx context.Context, url string) (Local, error) { return attach(ctx, url) }

// Detach removes a mounted drive.
func Detach(ctx context.Context, local Local) error { return detach(ctx, local) }

// Open shows a mounted drive in the system's file manager.
func Open(ctx context.Context, local Local) error { return open(ctx, local) }
