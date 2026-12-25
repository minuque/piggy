package genui

type textProps struct {
	Text string `json:"text"`
}

func viewText(c Context, p textProps) {
	c.Markdown(c.Key("md"), p.Text)
}
