package terminal

import "testing"

func TestSGRMouseAndKeyboard(t *testing.T) {
 var p InputParser
 feed:=func(s string)(InputEvent,bool){var e InputEvent;var ok bool;for i:=0;i<len(s);i++ {e,ok=p.Feed(s[i])};return e,ok}
 e,ok:=feed("\x1b[<0;12;7M")
 if !ok||e.Mouse==nil||e.Mouse.X!=11||e.Mouse.Y!=6||!e.Mouse.Press {t.Fatalf("bad press: %+v %v",e,ok)}
 e,ok=feed("\x1b[<0;12;7m")
 if !ok||e.Mouse==nil||e.Mouse.Press {t.Fatalf("bad release: %+v",e)}
 e,ok=feed("\x1b[<64;12;7M")
 if !ok||e.Mouse==nil||e.Mouse.Wheel!=1 {t.Fatalf("bad wheel: %+v",e)}
 e,ok=feed("\x1b[A")
 if !ok||e.Key!='w' {t.Fatalf("bad arrow: %+v",e)}
 e,ok=feed("q")
 if !ok||e.Key!='q' {t.Fatalf("bad key: %+v",e)}
}
