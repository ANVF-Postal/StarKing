package bridge

import "github.com/ANVF-Postal/StarKing/internal/sim"

// rememberTraversed preserves only the portion already flown when a new
// course replaces an active one. This keeps the grey trail continuous even
// though the rail controller resets its distance to zero when replanning.
func (u *UI) rememberTraversed(flight sim.FlightPlan) {
 if len(flight.Points)<2||flight.Distance<=0 {return}
 remaining:=flight.Distance
 appendDistinct:=func(p sim.Vec2) {
  if len(u.History)==0||u.History[len(u.History)-1]!=p {
   u.History=append(u.History,p)
  }
 }
 appendDistinct(flight.Points[0])
 for i:=1;i<len(flight.Points);i++ {
  segment:=flight.Points[i].Sub(flight.Points[i-1])
  length:=segment.Len()
  if length<=0 {continue}
  if remaining<length {
   appendDistinct(flight.Points[i-1].Add(segment.Scale(remaining/length)))
   return
  }
  appendDistinct(flight.Points[i])
  remaining-=length
  if remaining<=0 {return}
 }
}
