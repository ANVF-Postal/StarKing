package sim

import "testing"

func TestShipPushesAsteroidInThreeDimensions(t *testing.T) {
 w:=&World{Ship:Ship{Position:Vec2{X:0,Y:0},Velocity:Vec2{X:0,Y:12}},Asteroids:[]Asteroid{
  {ID:1,Position:Vec2{X:0,Y:10},Radius:6,Altitude:3,Seed:9},
 }}
 w.stepAsteroidBodies(.025)
 if w.Asteroids[0].Velocity.Y<=0 {t.Fatal("ship did not push rock")}
 old:=w.Asteroids[0].Position
 w.stepAsteroidBodies(.1)
 if w.Asteroids[0].Position.Y<=old.Y {t.Fatal("pushed rock did not drift")}
}

func TestHighSpeedCollisionCreatesNonCollidingFragments(t *testing.T) {
 w:=&World{Ship:Ship{Velocity:Vec2{Y:100}},Asteroids:[]Asteroid{{ID:3,Position:Vec2{Y:10},Radius:10,Seed:71}}}
 w.stepAsteroidBodies(.025)
 if len(w.Asteroids)<4 {t.Fatalf("expected shatter debris, got %d objects",len(w.Asteroids))}
 for _,a:=range w.Asteroids {if !a.Fragment {t.Fatal("shattered rock remains colliding")}}
}

func TestStaticDistantAsteroidsRemainStill(t *testing.T) {
 w:=NewWorld()
 old:=w.Asteroids[8].WorldPosition()
 w.stepAsteroidBodies(.025)
 if w.Asteroids[8].WorldPosition()!=old {t.Fatal("distant static asteroid moved")}
}
