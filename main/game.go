components {
  id: "script"
  component: "/main/game_manager.script"
}
components {
  id: "hud"
  component: "/main/hud.gui"
}
embedded_components {
  id: "wall_factory"
  type: "factory"
  data: "prototype: \"/prefabs/wall.go\"\n"
}
embedded_components {
  id: "floor_factory"
  type: "factory"
  data: "prototype: \"/prefabs/floor.go\"\n"
}
embedded_components {
  id: "spot_factory"
  type: "factory"
  data: "prototype: \"/prefabs/spot.go\"\n"
}
embedded_components {
  id: "box_factory"
  type: "factory"
  data: "prototype: \"/prefabs/box.go\"\n"
}
embedded_components {
  id: "player_factory"
  type: "factory"
  data: "prototype: \"/prefabs/player.go\"\n"
}
embedded_components {
  id: "step_sound"
  type: "sound"
  data: "sound: \"/assets/audio/step.wav\"\n"
  "looping: 0\n"
  "gain: 0.7\n"
}
embedded_components {
  id: "push_sound"
  type: "sound"
  data: "sound: \"/assets/audio/push.wav\"\n"
  "looping: 0\n"
  "gain: 0.85\n"
}
