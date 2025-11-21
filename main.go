package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"
)

type ResponseData struct {
	Code int    `json:"Code"`
	Msg  string `json:"Msg"`
	Data struct {
		Records []struct {
			RecordName  string `json:"record_name"`
			RecordValue string `json:"record_value"`
		} `json:"records"`
	} `json:"Data"`
}

const (
	RECORD_TYPE_A = "A"
	RECORD_CLASS  = "IN"
)

func main() {
	cmd := exec.Command("rndc", "reload")

	var chaincodeAddr string
	var zoneAddr string
	var timing int
	var zzm string

	flag.StringVar(&chaincodeAddr, "chaincodeAddr", "", "链码地址")
	flag.StringVar(&zoneAddr, "zoneAddr", "", "区域地址")
	flag.IntVar(&timing, "timing", 0, "定时（单位：秒）")
	flag.StringVar(&zzm, "zzm", "", "zzm")
	flag.Parse()

	if timing > 0 {
		ticker := time.NewTicker(time.Duration(timing) * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				fmt.Println("定时任务执行...")

				err := addRecordToNamedConf(chaincodeAddr, zoneAddr, zzm)
				if err != nil {
					fmt.Println("执行任务出错:", err)
					continue
				}

				output, err := cmd.CombinedOutput()
				if err != nil {
					fmt.Println("执行 rndc reload 出错:", err)
					continue
				}
				fmt.Println("命令输出:", string(output))
			}
		}
	}
}

func addRecordToNamedConf(chaincodeAddr string, zoneAddr string, zzm string) error {

	// 请求体
	requestData := []byte(fmt.Sprintf(`{
  "jsonrpc": "2.0",
  "method": "query",
  "params": {
    "type": 1,
    "chaincodeID": {
      "name": "%s"
    },
    "ctorMsg": {
      "function": "TopLevelGetAll",
      "args": []
    },
    "secureContext": "admin"
  },
  "id": 2
}`, zzm))

	resp, err := http.Post("http://"+chaincodeAddr, "application/json", bytes.NewBuffer(requestData))
	if err != nil {
		return fmt.Errorf("发送 POST 请求出错: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("请求失败，状态码: %d", resp.StatusCode)
	}

	bodyBytes, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("读取响应内容出错: %v", err)
	}

	// 第一层 JSON：解析 result.message（字符串）
	var raw map[string]interface{}
	err = json.Unmarshal(bodyBytes, &raw)
	if err != nil {
		return fmt.Errorf("解析 JSON 出错: %v", err)
	}

	result, ok := raw["result"].(map[string]interface{})
	if !ok {
		return fmt.Errorf("响应格式错误：缺少 result")
	}

	messageStr, ok := result["message"].(string)
	if !ok {
		return fmt.Errorf("响应格式错误：message 不是字符串")
	}

	// 第二层 JSON：解析 message 为 ResponseData 结构体
	var responseData ResponseData
	err = json.Unmarshal([]byte(messageStr), &responseData)
	if err != nil {
		return fmt.Errorf("解析 ResponseData 出错: %v", err)
	}

	records := responseData.Data.Records

	// ---- 修改 zone 文件 ----

	fileData, err := ioutil.ReadFile(zoneAddr)
	if err != nil {
		return fmt.Errorf("无法读取 zone 文件: %v", err)
	}

	lines := strings.Split(string(fileData), "\n")
	if len(lines) < 20675 {
		return fmt.Errorf("zone 文件行数不足，无法找到第 20676 行")
	}

	index20675 := 0
	for i, line := range lines {
		index20675 += len(line) + 1
		if i+1 >= 20675 {
			break
		}
	}

	file, err := os.OpenFile(zoneAddr, os.O_WRONLY|os.O_TRUNC, 0666)
	if err != nil {
		return fmt.Errorf("无法打开 zone 文件: %v", err)
	}
	defer file.Close()

	// 写回前 20675 行
	_, err = file.WriteString(string(fileData[:index20675]))
	if err != nil {
		return fmt.Errorf("写入 zone 文件失败: %v", err)
	}

	// 写入链码记录
	for _, record := range records {
		ip := strings.Split(record.RecordValue, ":")[0]

		_, err = fmt.Fprintf(file, "%s 86400 %s %s %s\n",
			record.RecordName, RECORD_CLASS, RECORD_TYPE_A, ip)
		if err != nil {
			return fmt.Errorf("写入记录失败: %v", err)
		}
	}

	return nil
}
