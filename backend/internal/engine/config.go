package engine

// LevelConfigs は外部パッケージからレベル設定を参照できるようにする
func LevelConfigs() map[int]LevelConfig {
	return levelConfigs
}
