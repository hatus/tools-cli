package pomodoro

// Cores de fundo que cada modo pode ter, na ordem do seletor do Pomofocus.
const (
	red    = "red"
	teal   = "teal"
	blue   = "blue"
	orange = "orange"
	purple = "purple"
	pink   = "pink"
	green  = "green"
	slate  = "slate"
)

// themeColors são as cores em 0xRRGGBB.
var themeColors = map[string]int32{
	red: 0xaf4949, teal: 0x297479, blue: 0x2f6a95, orange: 0xa6622a,
	purple: 0x6c4d89, pink: 0x9f4387, green: 0x4a7950, slate: 0x4f6878,
}

func themeNames() []string {
	return []string{red, teal, blue, orange, purple, pink, green, slate}
}

// lighten mistura rgb com branco, meio a meio: é o destaque suave sobre ele.
func lighten(rgb int32) int32 {
	mixed := int32(0)
	for _, shift := range []int{16, 8, 0} {
		channel := rgb >> shift & 0xff
		mixed |= (channel + 0xff) / 2 << shift
	}
	return mixed
}
