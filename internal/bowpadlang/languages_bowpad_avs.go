package bowpadlang

import (
	"strings"

	"github.com/egoist/mygo/ui/editor"
)

var avsKeywordSet = map[string]struct{}{}
var avsPluginSet = map[string]struct{}{}
var avsFilterSet = map[string]struct{}{}
var avsFunctionSet = map[string]struct{}{}
var avsClipPropSet = map[string]struct{}{}

func init() {
	fill := func(dst map[string]struct{}, list string) {
		for _, w := range strings.Fields(list) {
			dst[strings.ToLower(w)] = struct{}{}
		}
	}
	fill(avsKeywordSet, "function return global local try catch if else while for true false yes no last defined Eval int float string bool val clip array")
	fill(avsPluginSet, "LoadPlugin LoadVirtualDubPlugin LoadVFAPIPlugin LoadCPlugin LoadDll LoadPluginEx")
	fill(avsFilterSet, "AviSource AviFileSource DirectShowSource OpenDMLSource SegmentedAviSource SegmentedDirectShowSource ImageSource ImageReader WavSource BlankClip ColorBars ColorBarsHD ColorClip Blackness AviSynthSource Dissolve FadeIn FadeOut FadeIn0 FadeOut0 FadeIn2 FadeOut2 Trim Loop Reverse SelectEvery SelectEven SelectOdd Interleave AssumeFPS ChangeFPS ConvertFPS ResampleAudio Normalize Amplify MixAudio MergeChannels DelayAudio AudioDub AudioDubEx KillAudio KillVideo SoundOut ConvertAudioTo16bit ConvertAudioTo24bit ConvertAudioTo32bit ConvertAudioToFloat Overlay Layer Blur Sharpen GeneralConvolution SpatialSoften TemporalSoften Deen FluxSmoothT Merge ChromaShift FixBrokenChromaUpsampling Weave SeparateFields Bob ComplementParity AssumeTFF AssumeBFF AssumeFrameBased AssumeFieldBased Telecide Decimate FreezeFrame DeleteFrame DuplicateFrame Animate ApplyRange ConditionalFilter ScriptClip FrameEvaluate ConditionalReader WriteFile WriteFileIf WriteFileStart WriteFileEnd ImageWrite Subtitle ShowFrameNumber ShowSMPTE ShowTime Crop CropBottom AddBorders Letterbox StackHorizontal StackVertical ReduceBy2 VerticalReduceBy2 HorizontalReduceBy2 BilinearResize BicubicResize LanczosResize Lanczos4Resize Spline16Resize Spline36Resize GaussResize PointResize ConvertToRGB ConvertToRGB24 ConvertToRGB32 ConvertToYUY2 ConvertToYV12 ConvertToYV16 ConvertToYV24 ConvertBackToYUY2 FixLuminance Greyscale RGBAdjust Levels ColorYUV Tweak Saturate Invert FlipHorizontal FlipVertical TurnLeft TurnRight Turn180 Mask ResetMask ColorKeyMask ShowAlpha ShowRed ShowGreen ShowBlue ShowFiveVersions")
	fill(avsFunctionSet, "Abs Sin Cos Tan Asin Acos Atan Atan2 Pow Sqrt Log Log10 Exp Min Max Floor Ceil Round Int Float String FindStr RevStr StrLen SubStr LeftStr RightStr MidStr UCase LCase Trim Left Right StrRev Replace Chr Ord Hex Bin Dec IsInt IsFloat IsString IsClip IsBool IsAudio IsYV12 IsRGB IsRGB24 IsRGB32 Defined Exists ArraySize Select Average Sum")
	fill(avsClipPropSet, "width height framecount fps audiorate audiolength audiolengthf audioratef audiobits audiochannels pixel_type isrgb isyuy2 isplanar isrgb24 isrgb32 isyuv isyvu isyv12 getchannel")
}

// avsTokenizer implements BowPad's SCLEX_AVS literal styles for AviSynth:
// # line comments and /* */ block comments, strings (including triple-quoted
// strings), numbers, operators, keywords, built-in filters, plugins, built-in
// functions, clip properties after '.', user function names after 'function',
// and identifiers. State bits: 1 inside a block comment, 2 inside a triple
// quoted string.
type avsTokenizer struct{}

func (avsTokenizer) Tokenize(line string, state uint64, tokens []editor.Token) ([]editor.Token, uint64) {
	var b tokenRunBuilder
	b.reset(tokens)
	i := 0
	if state&1 != 0 {
		end := strings.Index(line, "*/")
		if end < 0 {
			b.add(len(line), editor.TokenComment)
			return b.finish(len(line), editor.TokenText), 1
		}
		b.add(end+2, editor.TokenComment)
		i = end + 2
	}
	if state&2 != 0 {
		end := strings.Index(line, `"""`)
		if end < 0 {
			b.add(len(line), editor.TokenString)
			return b.finish(len(line), editor.TokenText), 2
		}
		b.add(i+end+3, editor.TokenString)
		i += end + 3
	}
	expectFunctionName := false
	nextState := uint64(0)
	for i < len(line) {
		c := line[i]
		switch {
		case c == ' ' || c == '\t' || c == '\r':
			j := i + 1
			for j < len(line) && (line[j] == ' ' || line[j] == '\t' || line[j] == '\r') {
				j++
			}
			b.add(j, editor.TokenText)
			i = j
		case c == '#':
			b.add(len(line), editor.TokenComment)
			return b.finish(len(line), editor.TokenText), nextState
		case strings.HasPrefix(line[i:], "/*"):
			end := strings.Index(line[i+2:], "*/")
			if end < 0 {
				b.add(len(line), editor.TokenComment)
				return b.finish(len(line), editor.TokenText), 1
			}
			j := i + 2 + end + 2
			b.add(j, editor.TokenComment)
			i = j
		case strings.HasPrefix(line[i:], `"""`):
			end := strings.Index(line[i+3:], `"""`)
			if end < 0 {
				b.add(len(line), editor.TokenString)
				return b.finish(len(line), editor.TokenText), 2
			}
			j := i + 3 + end + 3
			b.add(j, editor.TokenString)
			i = j
		case c == '"':
			j := i + 1
			for j < len(line) {
				if line[j] == '\\' && j+1 < len(line) {
					j += 2
					continue
				}
				if line[j] == '"' {
					j++
					break
				}
				j++
			}
			if j > len(line) {
				j = len(line)
			}
			b.add(j, editor.TokenString)
			i = max(j, i+1)
		case isDigitByte(c):
			j := i + 1
			for j < len(line) && (isDigitByte(line[j]) || line[j] == '.' || line[j] == 'e' || line[j] == 'E' || line[j] == 'x' || line[j] == 'X' || isHexDigit(line[j])) {
				j++
			}
			b.add(j, editor.TokenNumber)
			i = j
		case c == '.' && i+1 < len(line) && (isASCIILetter(line[i+1]) || line[i+1] == '_'):
			j := i + 2
			for j < len(line) && (isASCIILetter(line[j]) || isDigitByte(line[j]) || line[j] == '_') {
				j++
			}
			if hasKey(avsClipPropSet, strings.ToLower(line[i+1:j])) {
				b.add(j, editor.TokenProperty) // CLIPPROP 000080
				i = j
			} else {
				// Chained filter call (clip.BicubicResize): '.' is an operator
				// and the following word is classified normally.
				b.add(i+1, editor.TokenOperator)
				i++
			}
		case isASCIILetter(c) || c == '_':
			j := i + 1
			for j < len(line) && (isASCIILetter(line[j]) || isDigitByte(line[j]) || line[j] == '_') {
				j++
			}
			word := line[i:j]
			lower := strings.ToLower(word)
			kind := editor.TokenVariable // IDENTIFIER $(KEYWORDS) 0000FF bold
			switch {
			case expectFunctionName:
				kind = editor.TokenStrong // USERDEFINE $(KEYWORD4) 000090 bold
				expectFunctionName = false
			case hasKey(avsKeywordSet, lower):
				kind = editor.TokenKeyword // KEYWORD $(KEYWORD2) 0000B0 bold
				expectFunctionName = lower == "function"
			case hasKey(avsPluginSet, lower):
				kind = editor.TokenType // PLUGIN 0080C0 bold
			case hasKey(avsFilterSet, lower):
				kind = editor.TokenFunction // FILTER 000080 bold
			case hasKey(avsFunctionSet, lower):
				kind = editor.TokenInserted // FUNCTION $(KEYWORD3) 0000A0 bold
			}
			b.add(j, kind)
			i = j
		case strings.ContainsRune("+-*/%=<>!&|^~?:", rune(c)):
			j := i + 1
			for j < len(line) && strings.ContainsRune("+-*/%=<>!&|^~?:", rune(line[j])) {
				j++
			}
			b.add(j, editor.TokenOperator) // OPERATOR 000080 bold
			i = j
		case strings.ContainsRune("()[]{},", rune(c)):
			b.add(i+1, editor.TokenPunctuation)
			i++
		default:
			b.add(i+1, editor.TokenText)
			i++
		}
	}
	return b.finish(len(line), editor.TokenText), nextState
}
