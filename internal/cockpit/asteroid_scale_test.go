package cockpit

import (
 "testing"

 "github.com/ANVF-Postal/StarKing/internal/render"
 "github.com/ANVF-Postal/StarKing/internal/sim"
 "github.com/ANVF-Postal/StarKing/internal/terminal"
)

// Check the actual half-block terminal viewport, not only raw renderer depth.
// A large rock above or below the ship must cover enough character cells to
// read as a boulder. Single-pixel glints do not satisfy this test.
func TestOpeningElevatedBouldersHaveTerminalScale(t *testing.T) {
 world:=sim.NewWorld()
 var upper,lower sim.Asteroid
 for _,a:=range world.Asteroids {
  if a.ID==4 {upper=a}
  if a.ID==5 {lower=a}
 }
 if upper.Radius<35||lower.Radius<35 {t.Fatal("missing elevated landmarks")}
 for _,size:=range []struct{cols,rows int}{{80,24},{100,32}} {
  fW,fH:=(size.cols-4)*2,(size.rows-10)*4
  // Compare identical frames with and without the selected rock, so a
  // station, star, or near-plane debris cannot accidentally pass the check.
  baseFrame:=render.NewFrame(fW,fH)
  render.NewRenderer(nil).Render(baseFrame,sim.Snapshot{Ship:world.Ship})
  baseScreen:=terminal.NewScreen(size.cols,size.rows)
  Encode(baseFrame,baseScreen,2,4,HalfBlock)
  for _,tc:=range []struct{name string; rock sim.Asteroid; upper bool}{
   {"above",upper,true},{"below",lower,false},
  } {
   t.Run(tc.name,func(t *testing.T){
    frame:=render.NewFrame(fW,fH)
    render.NewRenderer([]sim.Asteroid{tc.rock}).Render(frame,sim.Snapshot{
     Ship:world.Ship,Asteroids:[]sim.Asteroid{tc.rock},
    })
    screen:=terminal.NewScreen(size.cols,size.rows)
    Encode(frame,screen,2,4,HalfBlock)
    changed:=0
    contrasted:=0
    minX,maxX:=size.cols,-1
    minY,maxY:=size.rows,-1
    for y:=4;y<4+fH/4;y++ {
     for x:=2;x<2+fW/2;x++ {
      i:=y*size.cols+x
      if screen.Cells[i]==baseScreen.Cells[i] {continue}
      changed++
      contrast:=func(a,b render.RGB) int {
       d:=int(a.R)-int(b.R)
       if d<0 {d=-d}
       return d
      }
      topDiff:=contrast(screen.Cells[i].FG,baseScreen.Cells[i].FG)
      bottomDiff:=contrast(screen.Cells[i].BG,baseScreen.Cells[i].BG)
      if topDiff>15||bottomDiff>15 {contrasted++}
      if x<minX {minX=x}
      if x>maxX {maxX=x}
      if y<minY {minY=y}
      if y>maxY {maxY=y}
     }
    }
    if contrasted<10 {t.Fatalf("%dx%d %s boulder only has %d clearly contrasted cells; should stand out against dark sky",size.cols,size.rows,tc.name,contrasted)}
    if changed<14||maxX-minX<4||maxY-minY<2 {
     t.Fatalf("%dx%d %s boulder only occupies %d terminal cells, bounds (%d,%d)..(%d,%d); too small to read as a large object",size.cols,size.rows,tc.name,changed,minX,minY,maxX,maxY)
    }
    // The test subject must actually be elevated relative to the center.
    centerLine:=4+fH/8
    if tc.upper&&minY>=centerLine {t.Fatal("elevated upper boulder not above horizon")}
    if !tc.upper&&maxY<=centerLine {t.Fatal("lower boulder not below horizon")}
   })
  }
 }
}
