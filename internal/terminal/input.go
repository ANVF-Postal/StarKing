package terminal

import "fmt"

// MouseEvent is a terminal-cell mouse interaction decoded from SGR 1006.
type MouseEvent struct {
 X,Y int
 Button int
 Press bool
 Motion bool
 Wheel int
}

// InputParser consumes keyboard and SGR mouse sequences. Coordinates are zero-based.
type InputParser struct {
 state int
 digits string
}
type InputEvent struct {
 Key byte
 Mouse *MouseEvent
}
func (p *InputParser) Feed(b byte) (InputEvent,bool) {
 switch p.state {
 case 0:
  if b==27 {p.state=1;return InputEvent{},false}
  return InputEvent{Key:b},true
 case 1:
  p.state=0
  if b=='[' {p.state=2;return InputEvent{},false}
  return InputEvent{Key:27},true
 case 2:
  if b=='<' {p.state=3;p.digits="";return InputEvent{},false}
  p.state=0
  switch b {case 'A':return InputEvent{Key:'w'},true;case 'B':return InputEvent{Key:'s'},true;case 'C':return InputEvent{Key:'d'},true;case 'D':return InputEvent{Key:'a'},true}
  return InputEvent{},false
 case 3:
  if b>='0'&&b<='9'||b==';' {
   if len(p.digits)>=32 {p.state=0;return InputEvent{},false}
   p.digits+=string(b);return InputEvent{},false
  }
  p.state=0
  if b!='M'&&b!='m' {return InputEvent{},false}
  var button,x,y int
  if _,err:=fmt.Sscanf(p.digits,"%d;%d;%d",&button,&x,&y);err!=nil||x<1||y<1 {return InputEvent{},false}
  event:=&MouseEvent{X:x-1,Y:y-1,Button:button&3,Press:b=='M',Motion:button&32!=0}
  if button&64!=0 {if button&1==0 {event.Wheel=1}else{event.Wheel=-1}}
  return InputEvent{Mouse:event},true
 }
 p.state=0
 return InputEvent{},false
}
