package main

import "fmt"

// キャラクタの構造体
type Character struct {
  hp, maxHp, mp, maxMp int
  name string
}

var pc Character
var monster = make(map[string]Character, 2)
var battle_monster Character

// 初期化
func initialize() {
  // PCの作成
  pc = Character {
    15,
    15,
    15,
    15,
    "ゆうしゃ",
  }
  // 敵の作成
  monster["slime"] = Character {
    3,
    3,
    0,
    0,
    "すらいむ",
  }
}

// 描画
func draw(flg bool) {
  fmt.Println(pc.name)
  fmt.Printf("HP: %d/%d, MP: %d/%d\n", pc.hp, pc.maxHp, pc.mp, pc.maxMp)
  if true == flg {
    fmt.Print(battle_monster.name)
    fmt.Printf("(HP: %d/%d, MP: %d/%d)\n", battle_monster.hp, battle_monster.maxHp, battle_monster.mp, battle_monster.maxMp)
  }
}

// 戦闘用関数
func battle(target string) {
  // 戦うモンスターのピックアップ
  battle_monster = monster[target]

  //
  fmt.Println(battle_monster.name, "があらわれた!!")

  // 戦闘処理(ループ)
  var command string 
  for {
    // キーボードからの入力
    print("> ")
    fmt.Scan(&command)

    break
  }

}

func main() {
  // 初期化
  initialize()
  // 描画
  draw(false)

  battle("slime")
  draw(true)

  println("終了")
}
