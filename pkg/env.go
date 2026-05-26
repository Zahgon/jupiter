package pkg

var (
	appLogDir   string
	appMode     string
	appRegion   string
	appZone     string
	appHost     string
	appInstance string
	appPodIP    string
	appPodName  string
)

func InitEnv() { _ = "STUB: not implemented"; return }

func AppLogDir() string { _ = "STUB: not implemented"; return "" }

func SetAppLogDir(logDir string) {
	_ = "STUB: not implemented"

	// AppMode returns the current application mode.
	return
}

func AppMode() string { _ = "STUB: not implemented"; return "" }

func SetAppMode(mode string) { _ = "STUB: not implemented"; return }

func AppRegion() string { _ = "STUB: not implemented"; return "" }

func SetAppRegion(region string) { _ = "STUB: not implemented"; return }

func AppZone() string { _ = "STUB: not implemented"; return "" }

func SetAppZone(zone string) { _ = "STUB: not implemented"; return }

func AppHost() string { _ = "STUB: not implemented"; return "" }

func SetAppHost(host string) { _ = "STUB: not implemented"; return }

func AppInstance() string { _ = "STUB: not implemented"; return "" }

func SetAppInstance(instance string) { _ = "STUB: not implemented"; return }
