package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/jiayx/prep9/internal/state"
)

// modernAppTheme returns a clean, modern macOS-native light theme (Linear / Craft / Apple aesthetic).
func modernAppTheme() *ui.Theme {
	t := *ui.LightTheme()
	t.Background = s.Hex("#f5f6f8")
	t.Surface = s.Hex("#ffffff")
	t.SurfaceHover = s.Hex("#f1f4f9")
	t.SurfacePressed = s.Hex("#e5eaf2")
	t.Border = s.Hex("#e2e6ee")
	t.Text = s.Hex("#0f172a")
	t.TextMuted = s.Hex("#64748b")
	t.Accent = s.Hex("#2563eb")
	t.AccentHover = s.Hex("#1d4ed8")
	t.AccentPressed = s.Hex("#1e40af")
	t.AccentText = s.Hex("#ffffff")
	t.InactiveAccent = s.Hex("#94a3b8")
	t.Danger = s.Hex("#dc2626")
	t.Success = s.Hex("#16a34a")
	t.Warning = s.Hex("#d97706")
	t.Selection = s.RGBA(37, 99, 235, 0.22)
	t.Focus = s.Hex("#3b82f6")
	t.Radius = 8
	t.Spacing = 4
	t.FontSize = 13.5
	t.Scrollbar = s.RGBA(15, 23, 42, 0.20)
	return &t
}

// modernDarkTheme returns a clean macOS-native dark theme for Home / Library / Store / Review.
func modernDarkTheme() *ui.Theme {
	t := *ui.DarkTheme()
	t.Background = s.Hex("#0f172a")
	t.Surface = s.Hex("#1e293b")
	t.SurfaceHover = s.Hex("#263449")
	t.SurfacePressed = s.Hex("#334155")
	t.Border = s.Hex("#334155")
	t.Text = s.Hex("#f1f5f9")
	t.TextMuted = s.Hex("#94a3b8")
	t.Accent = s.Hex("#3b82f6")
	t.AccentHover = s.Hex("#2563eb")
	t.AccentPressed = s.Hex("#1d4ed8")
	t.AccentText = s.Hex("#ffffff")
	t.InactiveAccent = s.Hex("#64748b")
	t.Danger = s.Hex("#f87171")
	t.Success = s.Hex("#4ade80")
	t.Warning = s.Hex("#fbbf24")
	t.Selection = s.RGBA(59, 130, 246, 0.35)
	t.Focus = s.Hex("#60a5fa")
	t.Radius = 8
	t.Spacing = 4
	t.FontSize = 13.5
	t.Scrollbar = s.RGBA(241, 245, 249, 0.22)
	return &t
}

func appThemeFor(mode state.ThemeMode) *ui.Theme {
	if mode == state.ThemeDark {
		return modernDarkTheme()
	}
	return modernAppTheme()
}

// WorkspacePalette provides semantic light/dark color tokens for all workspace & review views.
type WorkspacePalette struct {
	IsDark        bool
	SubtleBg      s.Color
	SubtleBdr     s.Color
	Divider       s.Color
	RowHover      s.Color
	ChipBg        s.Color
	ChipFg        s.Color
	BlueBg        s.Color
	BlueFg        s.Color
	BlueBdr       s.Color
	GreenBg       s.Color
	GreenFg       s.Color
	GreenBdr      s.Color
	RedBg         s.Color
	RedFg         s.Color
	RedBdr        s.Color
	AmberBg       s.Color
	AmberFg       s.Color
	AmberBdr      s.Color
	FocusCardBg   s.Color
	FocusCardBdr  s.Color
	BodyText      s.Color
	SecondaryText s.Color
	EvBg          s.Color
	EvFg          s.Color
	EvFocusBg     s.Color
	EvFocusFg     s.Color
	EvBadgeBg     s.Color
	EvBadgeFg     s.Color
}

func workspacePalette() WorkspacePalette {
	if ui.Untrack(ui.Current().Theme).Dark {
		return WorkspacePalette{
			IsDark:        true,
			SubtleBg:      s.Hex("#162032"),
			SubtleBdr:     s.Hex("#293548"),
			Divider:       s.Hex("#293548"),
			RowHover:      s.Hex("#243247"),
			ChipBg:        s.Hex("#263449"),
			ChipFg:        s.Hex("#cbd5e1"),
			BlueBg:        s.Hex("#1e3a5f"),
			BlueFg:        s.Hex("#93c5fd"),
			BlueBdr:       s.Hex("#2b4d7e"),
			GreenBg:       s.Hex("#0f2e24"),
			GreenFg:       s.Hex("#6ee7b7"),
			GreenBdr:      s.Hex("#14532d"),
			RedBg:         s.Hex("#3b1518"),
			RedFg:         s.Hex("#fca5a5"),
			RedBdr:        s.Hex("#7f1d1d"),
			AmberBg:       s.Hex("#33250b"),
			AmberFg:       s.Hex("#fcd34d"),
			AmberBdr:      s.Hex("#78350f"),
			FocusCardBg:   s.Hex("#17253d"),
			FocusCardBdr:  s.Hex("#60a5fa"),
			BodyText:      s.Hex("#e2e8f0"),
			SecondaryText: s.Hex("#cbd5e1"),
			EvBg:          s.Hex("#4d3808"),
			EvFg:          s.Hex("#fef08a"),
			EvFocusBg:     s.Hex("#1d4ed8"),
			EvFocusFg:     s.Hex("#ffffff"),
			EvBadgeBg:     s.Hex("#78350f"),
			EvBadgeFg:     s.Hex("#fde68a"),
		}
	}
	return WorkspacePalette{
		IsDark:        false,
		SubtleBg:      s.Hex("#f8fafc"),
		SubtleBdr:     s.Hex("#e2e8f0"),
		Divider:       s.Hex("#eef1f6"),
		RowHover:      s.Hex("#f8fafc"),
		ChipBg:        s.Hex("#f1f5f9"),
		ChipFg:        s.Hex("#475569"),
		BlueBg:        s.Hex("#eff6ff"),
		BlueFg:        s.Hex("#1d4ed8"),
		BlueBdr:       s.Hex("#dbeafe"),
		GreenBg:       s.Hex("#ecfdf5"),
		GreenFg:       s.Hex("#047857"),
		GreenBdr:      s.Hex("#bbf7d0"),
		RedBg:         s.Hex("#fef2f2"),
		RedFg:         s.Hex("#dc2626"),
		RedBdr:        s.Hex("#fecaca"),
		AmberBg:       s.Hex("#fffbeb"),
		AmberFg:       s.Hex("#b45309"),
		AmberBdr:      s.Hex("#fde68a"),
		FocusCardBg:   s.Hex("#f8fbff"),
		FocusCardBdr:  s.Hex("#2563eb"),
		BodyText:      s.Hex("#1e293b"),
		SecondaryText: s.Hex("#334155"),
		EvBg:          s.Hex("#fef08a"),
		EvFg:          s.Hex("#713f12"),
		EvFocusBg:     s.Hex("#dbeafe"),
		EvFocusFg:     s.Hex("#1e3a8a"),
		EvBadgeBg:     s.Hex("#fde68a"),
		EvBadgeFg:     s.Hex("#92400e"),
	}
}

// ExamPalette holds the pixel-exact Official Inspera color tokens for all 3 contrast modes.
type ExamPalette struct {
	IsDark         bool
	Surface        s.Color
	SurfaceAlt     s.Color
	PartBannerBg   s.Color
	PartBannerBdr  s.Color
	Border         s.Color
	BorderStrong   s.Color
	Text           s.Color
	TextSecondary  s.Color
	TextMuted      s.Color
	BrandRed       s.Color
	ActiveBlue     s.Color
	SelectedRowBg  s.Color
	SelectedRowFg  s.Color
	AttemptedGreen s.Color
	UnattemptedBar s.Color
	HighlightBg    s.Color
	HighlightFg    s.Color
	NoteBg         s.Color
	NoteFg         s.Color
	OverlapBg      s.Color
	OverlapFg      s.Color
	SubmitTileBg   s.Color
	InputBg        s.Color
	AlertRed       s.Color
}

func paletteFor(mode state.ContrastMode) ExamPalette {
	switch mode {
	case state.ContrastWhiteOnBlack:
		return ExamPalette{
			IsDark:         true,
			Surface:        s.Hex("#0d0d0d"),
			SurfaceAlt:     s.Hex("#171717"),
			PartBannerBg:   s.Hex("#1a1a1a"),
			PartBannerBdr:  s.Hex("#444444"),
			Border:         s.Hex("#444444"),
			BorderStrong:   s.Hex("#888888"),
			Text:           s.Hex("#ffffff"),
			TextSecondary:  s.Hex("#cbd5e1"),
			TextMuted:      s.Hex("#94a3b8"),
			BrandRed:       s.Hex("#ef4444"),
			ActiveBlue:     s.Hex("#38bdf8"),
			SelectedRowBg:  s.Hex("#1e3a5f"),
			SelectedRowFg:  s.Hex("#ffffff"),
			AttemptedGreen: s.Hex("#22c55e"),
			UnattemptedBar: s.Hex("#475569"),
			HighlightBg:    s.Hex("#5c5100"),
			HighlightFg:    s.Hex("#ffffff"),
			NoteBg:         s.Hex("#2b52c6"),
			NoteFg:         s.Hex("#ffffff"),
			OverlapBg:      s.Hex("#ed7df8"),
			OverlapFg:      s.Hex("#000000"),
			SubmitTileBg:   s.Hex("#1f1f1f"),
			InputBg:        s.Hex("#000000"),
			AlertRed:       s.Hex("#f87171"),
		}
	case state.ContrastYellowOnBlack:
		return ExamPalette{
			IsDark:         true,
			Surface:        s.Hex("#0a0a00"),
			SurfaceAlt:     s.Hex("#161600"),
			PartBannerBg:   s.Hex("#1a1a00"),
			PartBannerBdr:  s.Hex("#7c7200"),
			Border:         s.Hex("#7c7200"),
			BorderStrong:   s.Hex("#d4c400"),
			Text:           s.Hex("#ffeb3b"),
			TextSecondary:  s.Hex("#fff176"),
			TextMuted:      s.Hex("#fbc02d"),
			BrandRed:       s.Hex("#ffeb3b"),
			ActiveBlue:     s.Hex("#ffffff"),
			SelectedRowBg:  s.Hex("#3d3800"),
			SelectedRowFg:  s.Hex("#ffeb3b"),
			AttemptedGreen: s.Hex("#a3e635"),
			UnattemptedBar: s.Hex("#665e00"),
			HighlightBg:    s.Hex("#5c5100"),
			HighlightFg:    s.Hex("#ffffff"),
			NoteBg:         s.Hex("#2b52c6"),
			NoteFg:         s.Hex("#ffffff"),
			OverlapBg:      s.Hex("#ed7df8"),
			OverlapFg:      s.Hex("#000000"),
			SubmitTileBg:   s.Hex("#1c1a00"),
			InputBg:        s.Hex("#000000"),
			AlertRed:       s.Hex("#f87171"),
		}
	default:
		// Official Inspera "Black on white" — pixel-sampled from live demo-ielts.inspera.com/player/
		return ExamPalette{
			Surface:        s.Hex("#ffffff"),
			SurfaceAlt:     s.Hex("#f8fafc"),
			PartBannerBg:   s.Hex("#f1f2ec"),
			PartBannerBdr:  s.Hex("#d5d7d0"),
			Border:         s.Hex("#d8d8d8"),
			BorderStrong:   s.Hex("#888888"),
			Text:           s.Hex("#111827"),
			TextSecondary:  s.Hex("#475569"),
			TextMuted:      s.Hex("#64748b"),
			BrandRed:       s.Hex("#e31837"),
			ActiveBlue:     s.Hex("#2b52c6"),
			SelectedRowBg:  s.Hex("#bfd7ed"),
			SelectedRowFg:  s.Hex("#111827"),
			AttemptedGreen: s.Hex("#16a34a"),
			UnattemptedBar: s.Hex("#d1d5db"),
			HighlightBg:    s.Hex("#754e5a"),
			HighlightFg:    s.Hex("#ffffff"),
			NoteBg:         s.Hex("#2b52c6"),
			NoteFg:         s.Hex("#ffffff"),
			OverlapBg:      s.Hex("#ed7df8"),
			OverlapFg:      s.Hex("#000000"),
			SubmitTileBg:   s.Hex("#ebebeb"),
			InputBg:        s.Hex("#ffffff"),
			AlertRed:       s.Hex("#dc2626"),
		}
	}
}

func baseFontSize(size state.TextSizeMode) float32 {
	switch size {
	case state.TextSizeLarge:
		return 18.5
	case state.TextSizeExtraLarge:
		return 22
	default:
		return 16
	}
}
