components {
  id: "script"
  component: "/main/main.script"
}
embedded_components {
  id: "title_proxy"
  type: "collectionproxy"
  data: "collection: \"/main/title.collection\"\n"
  ""
}
embedded_components {
  id: "game_proxy"
  type: "collectionproxy"
  data: "collection: \"/main/game.collection\"\n"
  ""
}
embedded_components {
  id: "bgm_sound"
  type: "sound"
  data: "sound: \"/assets/audio/bgm.ogg\"\n"
  "looping: 1\n"
  "gain: 0.45\n"
  ""
}
embedded_components {
  id: "all_clear_sound"
  type: "sound"
  data: "sound: \"/assets/audio/all_clear.ogg\"\n"
  "gain: 0.55\n"
  ""
}
embedded_components {
  id: "win_sound"
  type: "sound"
  data: "sound: \"/assets/audio/win.ogg\"\n"
  "gain: 0.8\n"
  ""
}
embedded_components {
  id: "ending_sound"
  type: "sound"
  data: "sound: \"/assets/audio/ending.ogg\"\n"
  "looping: 0\n"
  "gain: 0.65\n"
}
