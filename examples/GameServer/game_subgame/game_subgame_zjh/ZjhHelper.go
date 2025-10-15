package game_subgame_zjh

import "github.com/emirpasic/gods/v2/lists/arraylist"

// 定义ZjhHelper结构体
type ZjhHelper struct {
	MJPai []string // 声明字段，不在这里初始化
}

/*
	规则
♠ Spades（黑桃） → S
♥ Hearts（红桃） → H
♦ Diamonds（方块） → D
♣ Clubs（梅花） → C
花色大小顺序
♠A > ♥A > ♦A > ♣A
大小王
Black Joker / Small Joker → BJ 或 SJ

一个花色13张牌x4=52 +2 =54
♠ Spades（黑桃） → E
♥ Hearts（红桃） → H
♦ Diamonds（方块） → F
♣ Clubs（梅花） → M
*/
// 初始化ZjhHelper的方法
func NewZjhHelper() *ZjhHelper {
	return &ZjhHelper{
		MJPai: []string{
			"02F", "03F", "04F", "05F", "06F", "07F", "08F", "09F", "10F", "11F", "12F", "13F", "14F",
			"02M", "03M", "04M", "05M", "06M", "07M", "08M", "09M", "10M", "11M", "12M", "13M", "14M",
			"02H", "03H", "04H", "05H", "06H", "07H", "08H", "09H", "10H", "11H", "12H", "13H", "14H",
			"02E", "03E", "04E", "05E", "06E", "07E", "08E", "09E", "10E", "11E", "12E", "13E", "14E",
		},
	}
}

// 创建一副牌
func (t *ZjhHelper) CreateMJP() *arraylist.List[string] {
	diPai := arraylist.New[string]()
	// 遍历源列表并添加到新列表（emirpasic/gods的AddAll不直接支持列表参数）
	for _, val := range t.MJPai {
		diPai.Add(val)
	}
	return diPai
}
