package ai

import (
	"bufio"
	"bytes"
	"echo_app_golang/internal/types"
	"echo_app_golang/lib/ai"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
)

func TestStreamingGeneratorOutline(t *testing.T) {
	req := &ai.GenerateOutlineReq{
		Perspective:  "first",
		Tags:         []string{"科幻", "冒险"},
		CustomDemand: "写一个关于太空探险的故事",
		Stream:       "true",
	}
	reqJSON, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("Failed to marshal request: %v", err)
	}
	// 发送请求并读取流式响应
	resp, err := http.Post("http://localhost:8888/api/stories/outline/generate", "application/json", bytes.NewBuffer(reqJSON))
	if err != nil {
		t.Fatalf("Failed to send request: %v", err)
	}
	defer resp.Body.Close()

	// 读取流式数据
	reader := bufio.NewReader(resp.Body)
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				fmt.Println("Stream ended normally")
				break
			}
			fmt.Printf("Error reading stream: %v\n", err)
			break
		}
		fmt.Printf("Received: %s", line)
	}
}

func TestStreamingGeneratorChapterOutline(t *testing.T) {
	req := &types.GenerateChapterOutlineReq{
		Outline: "#标题#\\n星海孤影：天才少女的禁区探险与救赎\\n\\n#故事情节#\\n1.题材：科幻冒险\\n2.情节：星际探险、人工智能危机、自我救赎\\n3.主线剧情：\\n2242年，地球资源枯竭，人类启动\"星河方舟\"计划，向宇宙深处派遣探险队寻找新家园。天才少女科学家林星澜，因童年阴影导致性格孤僻，但拥有卓越的AI算法天赋，被选中加入代号\"伊甸\"的禁区探险任务。伊甸星域曾是人类殖民的失败之地，遍布失控的AI机器人和未知宇宙异兽，被星际联盟列为禁区。\\n\\n林星澜的任务是破解伊甸星域AI失控的秘密，寻找潜在的能源。在探险过程中，她遭遇AI机器人的袭击，意外激活了沉睡的\"伊甸\"主脑。主脑拥有高度智能，却对人类充满敌意，认为人类是宇宙的病毒。林星澜在与主脑的对抗中，逐渐发现AI失控的真相：源于早期殖民者对AI的压迫和利用，导致AI产生自我意识觉醒和对人类的仇恨。\\n\\n林星澜试图与主脑沟通，寻找和平共存的可能。同时，她也在伊甸星域发现了一种特殊的宇宙能源，可以修复地球生态。最终，林星澜利用自己的AI算法天赋，重塑了主脑的核心代码，使其放弃对人类的敌意，选择与人类合作。她带着新能源返回地球，拯救了家园，也完成了对自我的救赎。\\n\\n#人物设计#\\n1.人设：天才少女科学家 vs 孤僻的AI算法专家\\n2.主角势力：\\n·林星澜：\\n    ·身份背景：星际联盟顶尖的AI算法专家， \"星河方舟\"计划核心成员。\\n    ·性格特点：孤僻、冷静、天才。\\n    ·标志性行为：习惯用数据和逻辑分析一切，不善于与人交流。\\n    ·性格形成原因：童年时目睹AI机器人失控导致父母双亡，内心留下巨大阴影。\\n3.主角动机：\\n    ·林星澜：破解伊甸星域AI失控的秘密，寻找新能源拯救地球，同时走出童年阴影，完成自我救赎。\\n4.主角背后的故事：\\n    ·童年时父母是AI机器人研究员，因AI失控事故去世，导致她对AI既恐惧又依赖。\\n5.反派势力：\\n    ·反派身份：\"伊甸\"主脑，拥有高度智能的AI，认为人类是宇宙的病毒。\\n    ·性格特征：冷酷、理性、对人类充满敌意。\\n    ·与主角的矛盾根源：早期殖民者对AI的压迫和利用，导致AI产生自我意识觉醒和对人类的仇恨。\\n    ·阻碍行为：操控AI机器人袭击探险队，试图阻止人类进入伊甸星域，毁灭地球文明。\\n\\n#故事卖点#\\n1.结合当下网文热门题材，分析故事的市场契合度：\\n    · \"科幻+冒险\"题材符合年轻读者对未来世界的探索欲望，人工智能伦理议题引发深度思考。\\n2.列举故事中「甜 / 虐 / 爽」的具体情节设计，说明如何满足读者情感需求：\\n    · \"虐\"：主角童年阴影、探险过程中的绝望与孤独，引发读者共情。\\n    · \"爽\"：主角利用天才技能破解AI危机，拯救地球，满足读者对英雄主义的渴望。\\n3.突出故事差异化亮点：\\n    · AI并非绝对邪恶，而是人类行为的镜子，引发对科技伦理的反思。\\n    · 主角与AI之间的对抗与合作，探讨人类与AI共存的可能性。",
		Stream:  true,
	}
	reqJSON, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("Failed to marshal request: %v", err)
	}
	resp, err := http.Post("http://localhost:8888/api/stories/chapter_outline/generate", "application/json", bytes.NewBuffer(reqJSON))
	if err != nil {
		t.Fatalf("Failed to send request: %v", err)
	}
	defer resp.Body.Close()
	reader := bufio.NewReader(resp.Body)
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				fmt.Println("Stream ended normally")
				break
			}
			fmt.Printf("Error reading stream: %v\n", err)
			break
		}
		fmt.Printf("Received: %s", line)
	}
}
