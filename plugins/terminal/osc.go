package terminal

import "slices"

// oscLimit bounds the text of an OSC that OnOSC receives. A longer one is
// dropped whole, as is one that a program leaves unterminated.
const oscLimit = 4096

// oscScanner finds in a program's output the operating system commands
// (ESC ] number ; text, ended by BEL or ESC \) whose numbers Options.OSC
// lists, across the reads that split them. The terminal itself ignores
// commands it does not know, such as a program's private status reports.
type oscScanner struct {
	numbers []int
	state   oscState
	number  int
	digits  int
	text    []byte
	over    bool
}

type oscState uint8

const (
	oscGround oscState = iota
	oscEscape          // after ESC
	oscNumber          // after ESC ], reading the number
	oscText            // after the number's ';', keeping the text
	oscSkip            // in a command OnOSC does not receive
	oscEnd             // after ESC in a command: ST, or the start of another sequence
)

// feed scans p and calls found with each complete command it lists, in
// order.
func (s *oscScanner) feed(p []byte, found func(number int, text string)) {
	for _, b := range p {
		switch s.state {
		case oscGround:
			if b == 0x1b {
				s.state = oscEscape
			}
		case oscEscape:
			switch b {
			case ']':
				s.state, s.number, s.digits = oscNumber, 0, 0
			case 0x1b:
			default:
				s.state = oscGround
			}
		case oscNumber:
			switch {
			case b >= '0' && b <= '9' && s.digits < 6:
				s.number = s.number*10 + int(b-'0')
				s.digits++
			case b == ';' && s.digits > 0 && slices.Contains(s.numbers, s.number):
				s.state, s.text, s.over = oscText, s.text[:0], false
			default:
				s.skip(b)
			}
		case oscText:
			switch b {
			case 0x07:
				s.finish(found)
			case 0x1b:
				s.state = oscEnd
			case 0x18, 0x1a: // CAN and SUB cancel the command.
				s.state = oscGround
			default:
				if len(s.text) < oscLimit {
					s.text = append(s.text, b)
				} else {
					s.over = true
				}
			}
		case oscSkip:
			s.skip(b)
		case oscEnd:
			if b == '\\' {
				s.finish(found)
				break
			}
			// Another sequence starts: the command is cut short.
			s.state = oscEscape
			if b != 0x1b {
				s.state = oscGround
				if b == ']' {
					s.state, s.number, s.digits = oscNumber, 0, 0
				}
			}
		}
	}
}

// skip leaves a command OnOSC does not receive, or one cut short.
func (s *oscScanner) skip(b byte) {
	switch b {
	case 0x07, 0x18, 0x1a:
		s.state = oscGround
	case 0x1b:
		s.state, s.over = oscEnd, true
	default:
		s.state = oscSkip
	}
}

func (s *oscScanner) finish(found func(number int, text string)) {
	s.state = oscGround
	if !s.over && found != nil {
		found(s.number, string(s.text))
	}
}
