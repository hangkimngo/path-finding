package cli

type Args struct {
	MapPath string
	Start   string
	End     string
	Trains  int
}

func Parse(argv []string) (Args, error)
