package encoding

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
	"unsafe"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/encoding/korean"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/encoding/traditionalchinese"
)

// Encodings supported by MyGoPad. The names are the ones shown in the
// status bar and in the Load as / Convert to menus.
const (
	EncUTF8     = "UTF-8"
	EncUTF8BOM  = "UTF-8 BOM"
	EncUTF16LE  = "UTF-16 LE"
	EncUTF16BE  = "UTF-16 BE"
	EncUTF32LE  = "UTF-32 LE"
	EncUTF32BE  = "UTF-32 BE"
	EncANSI     = "Windows-1252"
	EncLatin1   = "ISO-8859-1"
	EncGB18030  = "GB18030"
	EncGBK      = "GBK"
	EncBig5     = "Big5"
	EncShiftJIS = "Shift_JIS"
	EncEUCJP    = "EUC-JP"
	EncEUCKR    = "EUC-KR"
)

// EncodingNames lists every encoding the app can load and save, in menu order.
var EncodingNames = []string{
	EncUTF8, EncUTF8BOM, EncUTF16LE, EncUTF16BE, EncUTF32LE, EncUTF32BE,
	EncANSI, EncLatin1, EncGB18030, EncGBK, EncBig5, EncShiftJIS, EncEUCJP, EncEUCKR,
}

// encodingBOM returns the byte order mark of enc, or nil.
func EncodingBOM(enc string) []byte {
	switch enc {
	case EncUTF8BOM:
		return []byte{0xEF, 0xBB, 0xBF}
	case EncUTF16LE:
		return []byte{0xFF, 0xFE}
	case EncUTF16BE:
		return []byte{0xFE, 0xFF}
	case EncUTF32LE:
		return []byte{0xFF, 0xFE, 0x00, 0x00}
	case EncUTF32BE:
		return []byte{0x00, 0x00, 0xFE, 0xFF}
	}
	return nil
}

// isBinaryData reports whether data looks like a binary file rather than
// text. UTF-16 and UTF-32 text contains NUL bytes, so BOM-marked Unicode text
// is not binary.
func isBinaryData(data []byte) bool {
	switch {
	case bytes.HasPrefix(data, []byte{0xFF, 0xFE}),
		bytes.HasPrefix(data, []byte{0xFE, 0xFF}),
		bytes.HasPrefix(data, []byte{0x00, 0x00, 0xFE, 0xFF}):
		return false
	}
	return bytes.IndexByte(data, 0) >= 0
}

// detectEncoding guesses a file's encoding from its BOM and contents. Files
// that are valid UTF-8 are UTF-8; files with BOMs are what the BOM says;
// other files use fallback, or Windows-1252 when fallback is empty.
func detectEncoding(data []byte, fallback string) string {
	switch {
	case bytes.HasPrefix(data, []byte{0xEF, 0xBB, 0xBF}):
		return EncUTF8BOM
	case bytes.HasPrefix(data, []byte{0xFF, 0xFE, 0x00, 0x00}):
		return EncUTF32LE
	case bytes.HasPrefix(data, []byte{0x00, 0x00, 0xFE, 0xFF}):
		return EncUTF32BE
	case bytes.HasPrefix(data, []byte{0xFF, 0xFE}):
		return EncUTF16LE
	case bytes.HasPrefix(data, []byte{0xFE, 0xFF}):
		return EncUTF16BE
	}
	if len(data) == 0 {
		return EncUTF8
	}
	// NUL bytes are valid UTF-8, so check for BOM-less UTF-32/16 before
	// accepting the bytes as UTF-8.
	if enc := detectBOMlessUTF32(data); enc != "" {
		return enc
	}
	if enc := detectBOMlessUTF16(data); enc != "" {
		return enc
	}
	if utf8.Valid(data) {
		return EncUTF8
	}
	if fallback != "" && fallback != EncUTF8 && fallback != EncUTF8BOM {
		return fallback
	}
	if enc := detectLegacyEncoding(data); enc != "" {
		return enc
	}
	return EncANSI
}

// legacyEncodingCandidates are the multi-byte encodings tried for files that
// are neither BOM-marked, UTF-16/32 nor valid UTF-8, in preference order for
// equal scores. GB18030 is tried only when GBK cannot decode the data because
// it is a superset of GBK.
var legacyEncodingCandidates = []string{
	EncGBK, EncBig5, EncShiftJIS, EncEUCJP, EncEUCKR,
}

// detectLegacyEncoding picks the most plausible CJK legacy encoding for
// non-UTF-8 data, or "" when the bytes do not look like CJK text (in which
// case the caller falls back to Windows-1252). A GBK/GB18030 file opened on
// a Chinese Windows system used to show up as Windows-1252 mojibake; scoring
// the decoded text fixes that without guessing on Latin-1 text.
func detectLegacyEncoding(data []byte) string {
	sample := data
	if len(sample) > 64<<10 {
		sample = sample[:64<<10]
	}
	// Drop a possibly split trailing multi-byte sequence from the sample.
	if len(data) > len(sample) && len(sample) > 8 {
		sample = sample[:len(sample)-4]
	}
	ansiDecoded, _ := decodeWithEncoding(sample, EncANSI)
	ansiScore, _ := scoreDecodedText(ansiDecoded)
	bestEnc := ""
	bestScore := 0.0
	consider := func(encName string) {
		decoded, err := decodeStrictSample(sample, encName)
		if err != nil {
			return
		}
		score, stats := scoreDecodedText(decoded)
		// Require real CJK content; a lone CJK character in otherwise
		// Latin text is usually a coincidental valid byte pair.
		if stats.cjk < 2 && !(stats.cjk == 1 && stats.latinLetters == 0) {
			return
		}
		if stats.cjk == 0 || score < 5 || score <= ansiScore+1.5 {
			return
		}
		if score > bestScore {
			bestScore, bestEnc = score, encName
		}
	}
	gbkOK := false
	for _, encName := range legacyEncodingCandidates {
		if encName == EncGBK {
			if decoded, err := decodeStrictSample(sample, EncGBK); err == nil {
				score, stats := scoreDecodedText(decoded)
				if stats.cjk > 0 && (score >= 5 && score > ansiScore+1.5) {
					gbkOK = true
				}
			}
			consider(EncGBK)
			continue
		}
		consider(encName)
	}
	// GB18030 covers four-byte sequences GBK cannot decode.
	if !gbkOK {
		decoded, err := decodeStrictSample(sample, EncGB18030)
		if err == nil {
			score, stats := scoreDecodedText(decoded)
			if stats.cjk >= 2 && score >= 5 && score > ansiScore+1.5 && score > bestScore {
				bestScore, bestEnc = score, EncGB18030
			}
		}
	}
	return bestEnc
}

// decodeStrictSample decodes sample with encName and rejects invalid byte
// sequences: x/text decoders substitute U+FFFD for them.
func decodeStrictSample(sample []byte, encName string) (string, error) {
	e, ok := textEncoding(encName)
	if !ok {
		return "", fmt.Errorf("unknown encoding %q", encName)
	}
	out, err := e.NewDecoder().Bytes(sample)
	if err != nil {
		return "", err
	}
	s := string(out)
	if strings.ContainsRune(s, utf8.RuneError) {
		return "", fmt.Errorf("invalid %s byte sequence", encName)
	}
	return s, nil
}

type textStats struct {
	cjk          int
	latinLetters int
}

// commonHan contains frequent Simplified and Traditional Chinese characters
// plus common Japanese Kanji. It is only used to tell a correct CJK decoding
// from a wrong one that produces rare ideographs.
const commonHan = "的一是不了在人有我他这个们中来上大为和国地到以说时要就出会可也你对生能而子那得于着下自之年过发后作里用道行所然家种事成方多经么去法学如都同现当没动面起看定天分还进好小部其些主样理心她本前开但因只从想实日军者意无力它与长把机十民第公此已工使情明性知全三又关点正业外将两高间由问很最重并物手应战向头文体政美相见被利什二等产或新己制身果加西斯月话合回特代内信表化老给世位次度门任常先海通教儿原东声提立及比员解水名真论处走义各入几口认条平系气题活尔更别打女变四神总何电数安少报才结反受目太量再感建务做接必场件计管期市直德资命山金指克许统区保至队形社便空决治展马科司五基眼书非则听白却界达光放强即像难且权思王象完设式色路记南品住告类求据程北边死张该交规万取拉格望觉术领共确传师观清今切院让识候带导争运笑飞风步改收根干造言联持组每济车亲极林服快办议往元英士证近失转夫令准布始怎呢存未远叫台单影具罗字爱击流备兵连调深商算质团集百需价花党华城石级整府离况亚请技际约示复病息究线似官火断精满支视消越器容照须九增研写称企八功吗包片史委乎查轻易早曾除农找装广显吧阿李标谈吃图念六引历首医局突专费号尽另周较注语仅考落青随选列武红响虽推势参希古众构房半节土投某案黑维革划敌致陈律足态护七兴派孩验责营星够章音跟志底站严巴例防族供效续施留讲型料终答紧黄绝奇察母京段依批群项故按河米围江织害斗双境客纪采举杀攻父苏密低朝友诉止细愿千值仍男钱破网热助倒育属坐帝限船脸职速刻乐否刚威毛状率甚独球般普怕弹校苦创假久错承印晚兰试股拿脑预谁益阳若哪微尼继送急血惊伤素药适波夜省初喜卫源食险待述陆习置居劳财环排福纳欢雷警获模充负云停木游龙树疑层冷洲冲射略范竟句室异激汉村哈策演简卡罪判担州静退既衣您宗积余痛检差富灵协角占配征修皮挥胜降阶审沉坚善妈刘读啊超免压银买皇养伊怀执副乱抗犯追帮宣佛岁航优怪香著田铁控税左右份穿艺背阵草脚概恶块顿敢守酒岛托央户烈洋哥索胡款靠评版宝座释景顾弟登货互付伯慢欧换闻危忙核暗姐介坏讨丽良序升监临亮露永呼味野架域沙掉括舰鱼杂误湾吉减编楚肯测败屋跑梦散温困剑渐封救贵枪缺楼县尚毫移娘朋画班智亦耳恩短掌恐遗固席松秘谢鲁遇康虑幸均销钟诗藏赶剧票损忽巨炮旧端探湖录叶春乡附吸予礼港雨呀板庭妇归睛饭额含顺输摇招婚脱补谓督毒油疗旅泽材灭逐莫笔亡鲜词圣择寻厂睡博勒烟授诺伦岸奥唐卖俄炸载洛健堂旁宫喝借君禁阴园谋避抓荣姑孙逃牙束跳顶玉镇雪午练迫爷篇肉嘴馆遍凡础洞卷坦牛宁纸诸训私庄祖丝翻暴森塔默握戏隐熟骨访弱蒙歌店鬼软典欲萨伙遭盘爸扩盖弄雄稳忘亿刺拥徒姆杨齐赛趣曲刀床迎冰虚玩析窗醒妻透购替塞努休虎扬途侵刑绿兄迅套贸毕唯谷轮库迹尤竞街促延震弃甲伟麻川申缓潜闪售灯针哲络抵朱埃抱鼓植纯夏忍页杰筑折郑贝尊吴秀混臣雅振染盛怒舞圆搞狂措姓残秋培迷诚宽宇猛摆梅毁伸摩盟末乃悲拍丁赵硬麦蒋操耶阻订彩抽赞魔纷沿喊违妹浪汇币丰蓝殊献桌啦瓦莱援译夺汽烧距裁偏符勇触课敬哭懂墙召罚侠厅拜巧侧韩冒债曼融惯享戴童犹乘挂奖绍厚纵障讯涉彻刊丈爆乌役描洗玛患妙镜唱烦签仙彼弗症仿倾牌陷鸟轰咱菜闭奋庆撤泪茶疾缘播朗杜奶季丹狗尾仪偷奔珠虫驻孔宜艾桥淡翼恨繁体中文测试繁體測試日本語のテスト韓國語한국어，。！？；：、“”‘’（）《》【】—…"

var commonHanSet = func() map[rune]bool {
	m := make(map[rune]bool, len(commonHan)*2)
	for _, r := range commonHan {
		m[r] = true
	}
	return m
}()

// scoreDecodedText rates how much a decoding looks like real text. Correct
// CJK decodings score high on common Han characters, kana and Hangul;
// mojibake from decoding CJK bytes as Windows-1252 scores low.
func scoreDecodedText(s string) (float64, textStats) {
	var score float64
	var stats textStats
	for _, r := range s {
		switch {
		case r == utf8.RuneError:
			return -1e9, stats
		case r == '\n' || r == '\r' || r == '\t':
			score += 0.05
		case r >= 0x20 && r <= 0x7E:
			score += 0.1
			if r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' {
				stats.latinLetters++
			}
		case r < 0x20 || r == 0x7F || r >= 0x80 && r <= 0x9F:
			// Control characters are not normal in text files.
			return -1e9, stats
		case r >= 0x4E00 && r <= 0x9FFF:
			if commonHanSet[r] {
				score += 3.2
			} else {
				score += 0.5
			}
			stats.cjk++
		case r >= 0x3400 && r <= 0x4DBF || r >= 0x20000 && r <= 0x2FA1F:
			score += 0.3
			stats.cjk++
		case r >= 0x3040 && r <= 0x30FF:
			score += 3.5
			stats.cjk++
		case r >= 0xAC00 && r <= 0xD7A3:
			score += 2.4
			stats.cjk++
		case r >= 0x3000 && r <= 0x303F || r >= 0xFF01 && r <= 0xFF5E:
			score += 1.5
		case r >= 0x2010 && r <= 0x2027:
			score += 0.5
		case r >= 0xA0 && r <= 0xFF:
			score -= 0.2
		default:
			score += 0.1
		}
	}
	return score, stats
}

// detectBOMlessUTF16 notices the alternating zero bytes of mostly ASCII text
// stored as UTF-16 without a BOM.
func detectBOMlessUTF16(data []byte) string {
	if len(data) < 4 || len(data)%2 != 0 {
		return ""
	}
	n := min(len(data), 4096)
	n -= n % 2
	var evenZero, oddZero int
	for i := 0; i < n; i += 2 {
		if data[i] == 0 {
			evenZero++
		}
		if data[i+1] == 0 {
			oddZero++
		}
	}
	pairs := n / 2
	switch {
	case oddZero > pairs/2 && evenZero < pairs/4:
		return EncUTF16LE
	case evenZero > pairs/2 && oddZero < pairs/4:
		return EncUTF16BE
	}
	return ""
}

// detectBOMlessUTF32 notices UTF-32 without a BOM by the zero bytes of its
// code units.
func detectBOMlessUTF32(data []byte) string {
	if len(data) < 8 || len(data)%4 != 0 {
		return ""
	}
	n := min(len(data), 4096)
	n -= n % 4
	var zero [4]int
	for i := 0; i < n; i++ {
		if data[i] == 0 {
			zero[i%4]++
		}
	}
	units := n / 4
	le := zero[1] > units/2 && zero[2] > units/2 && zero[3] > units/2 && zero[0] < units/8
	be := zero[0] > units/2 && zero[1] > units/2 && zero[2] > units/2 && zero[3] < units/8
	switch {
	case le:
		return EncUTF32LE
	case be:
		return EncUTF32BE
	}
	return ""
}

// textEncoding returns the x/text encoding for enc, for the single-byte and
// multi-byte encodings. The Unicode encodings and UTF-8 are handled directly
// by decodeBytes and encodeString.
func textEncoding(enc string) (encoding.Encoding, bool) {
	switch enc {
	case EncANSI:
		return charmap.Windows1252, true
	case EncLatin1:
		return charmap.ISO8859_1, true
	case EncGB18030:
		return simplifiedchinese.GB18030, true
	case EncGBK:
		return simplifiedchinese.GBK, true
	case EncBig5:
		return traditionalchinese.Big5, true
	case EncShiftJIS:
		return japanese.ShiftJIS, true
	case EncEUCJP:
		return japanese.EUCJP, true
	case EncEUCKR:
		return korean.EUCKR, true
	}
	return nil, false
}

// decodeFileText decodes bytes read from a file into UTF-8. For UTF-8 it
// returns a string sharing data's bytes instead of copying the whole file;
// callers must not modify data afterwards. The buffer copies the text into its
// rope, so the shared bytes are released once loading finishes.
func decodeFileText(data []byte, enc string) (string, error) {
	if enc == EncUTF8 || enc == EncUTF8BOM {
		b := bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
		if len(b) == 0 {
			return "", nil
		}
		return unsafe.String(unsafe.SliceData(b), len(b)), nil
	}
	return decodeWithEncoding(data, enc)
}

// decodeWithEncoding decodes data in enc into UTF-8, keeping its line endings.
func decodeWithEncoding(data []byte, enc string) (string, error) {
	switch enc {
	case EncUTF8:
		return string(bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})), nil
	case EncUTF8BOM:
		return string(bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})), nil
	case EncUTF16LE, EncUTF16BE:
		data = bytes.TrimPrefix(data, []byte{0xFF, 0xFE})
		data = bytes.TrimPrefix(data, []byte{0xFE, 0xFF})
		if len(data)%2 != 0 {
			data = data[:len(data)-1]
		}
		u := make([]uint16, len(data)/2)
		for i := range u {
			if enc == EncUTF16LE {
				u[i] = binary.LittleEndian.Uint16(data[i*2:])
			} else {
				u[i] = binary.BigEndian.Uint16(data[i*2:])
			}
		}
		return string(utf16.Decode(u)), nil
	case EncUTF32LE, EncUTF32BE:
		data = bytes.TrimPrefix(data, []byte{0xFF, 0xFE, 0x00, 0x00})
		data = bytes.TrimPrefix(data, []byte{0x00, 0x00, 0xFE, 0xFF})
		var b bytes.Buffer
		for i := 0; i+3 < len(data); i += 4 {
			var r rune
			if enc == EncUTF32LE {
				r = rune(binary.LittleEndian.Uint32(data[i:]))
			} else {
				r = rune(binary.BigEndian.Uint32(data[i:]))
			}
			if !utf8.ValidRune(r) {
				r = utf8.RuneError
			}
			b.WriteRune(r)
		}
		return b.String(), nil
	}
	if e, ok := textEncoding(enc); ok {
		out, err := e.NewDecoder().Bytes(data)
		if err != nil {
			return "", fmt.Errorf("decode as %s: %w", enc, err)
		}
		return string(out), nil
	}
	return "", fmt.Errorf("unknown encoding %q", enc)
}

// encodeWithEncoding encodes UTF-8 text (with its line endings) in enc,
// including the encoding's BOM where it has one.
func encodeWithEncoding(text, enc string) ([]byte, error) {
	switch enc {
	case EncUTF8:
		return []byte(text), nil
	case EncUTF8BOM:
		return append(append([]byte{}, 0xEF, 0xBB, 0xBF), text...), nil
	case EncUTF16LE, EncUTF16BE:
		s := text
		if enc == EncUTF16LE {
			s = string(bytes.TrimPrefix([]byte(s), []byte{0xEF, 0xBB, 0xBF}))
		}
		u := utf16.Encode([]rune(s))
		out := make([]byte, 0, 2+len(u)*2)
		out = append(out, EncodingBOM(enc)...)
		for _, c := range u {
			var tmp [2]byte
			if enc == EncUTF16LE {
				binary.LittleEndian.PutUint16(tmp[:], c)
			} else {
				binary.BigEndian.PutUint16(tmp[:], c)
			}
			out = append(out, tmp[:]...)
		}
		return out, nil
	case EncUTF32LE, EncUTF32BE:
		out := append([]byte{}, EncodingBOM(enc)...)
		for _, r := range text {
			var tmp [4]byte
			if enc == EncUTF32LE {
				binary.LittleEndian.PutUint32(tmp[:], uint32(r))
			} else {
				binary.BigEndian.PutUint32(tmp[:], uint32(r))
			}
			out = append(out, tmp[:]...)
		}
		return out, nil
	}
	if e, ok := textEncoding(enc); ok {
		out, err := e.NewEncoder().Bytes([]byte(text))
		if err != nil {
			return nil, fmt.Errorf("text contains characters that %s cannot store; use Convert to to change the encoding first", enc)
		}
		// Some x/text encoders substitute HTML entities or question marks
		// for unrepresentable runes instead of failing. Verify the bytes
		// decode back to the same text so saving never silently loses data.
		back, err := e.NewDecoder().Bytes(out)
		if err != nil || string(back) != text {
			return nil, fmt.Errorf("text contains characters that %s cannot store; use Convert to to change the encoding first", enc)
		}
		return out, nil
	}
	return nil, fmt.Errorf("unknown encoding %q", enc)
}

// Exported API used by the application package.

func DetectEncoding(data []byte, fallback string) string { return detectEncoding(data, fallback) }
func DecodeWithEncoding(data []byte, enc string) (string, error) {
	return decodeWithEncoding(data, enc)
}
func DecodeFileText(data []byte, enc string) (string, error) { return decodeFileText(data, enc) }
func EncodeWithEncoding(text, enc string) ([]byte, error) {
	return encodeWithEncoding(text, enc)
}
func IsBinaryData(data []byte) bool { return isBinaryData(data) }
