package job

import (
	"context"
	"encoding/json"
	"fmt"
	"review-job/internal/conf"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/segmentio/kafka-go"
)

type JobWorker struct {
	KafkaReader *kafka.Reader
	esClient    *ESClient
	log         *log.Helper
}

type ESClient struct {
	*elasticsearch.TypedClient
	index string
}

func NewJobWorker(kafkaReader *kafka.Reader, esClient *ESClient, logger log.Logger) *JobWorker {
	return &JobWorker{
		KafkaReader: kafkaReader,
		esClient:    esClient,
		log:         log.NewHelper(logger),
	}
}

func NewKafkaReader(cfg *conf.Kafka) *kafka.Reader {
	return kafka.NewReader(kafka.ReaderConfig{
		Brokers: cfg.Brokers,
		GroupID: cfg.GroupId,
		Topic:   cfg.Topic,
	})
}

func NewESClient(cfg *conf.Elasticsearch) (*ESClient, error) {
	c := elasticsearch.Config{
		Addresses: cfg.Addresses,
	}
	client, err := elasticsearch.NewTypedClient(c)
	if err != nil {
		panic(err)
	}
	return &ESClient{
		TypedClient: client,
		index:       cfg.Index,
	}, nil
}

// Msg 定义kafka中接收到的数据
type Msg struct {
	Type     string `json:"type"`
	Database string `json:"database"`
	Table    string `json:"table"`
	IsDdl    bool   `json:"isDdl"`
	Data     []map[string]interface{}
}

func (w *JobWorker) Start(ctx context.Context) error {
	w.log.Debug("JobWorker start....")
	for {
		//1.从kafrka获取信息
		msg, err := w.KafkaReader.ReadMessage(ctx)
		if err != nil {
			return err
		}
		w.log.Infof("Received message: %s", string(msg.Value))
		//2.解析消息
		var msgData Msg
		if err := json.Unmarshal(msg.Value, &msgData); err != nil {
			w.log.Errorf("Failed to unmarshal message: %v", err)
			continue
		}
		//3.根据消息类型处理数据
		if msgData.Type == "INSERT" {
			for idx := range msgData.Data {
				w.indexDocument(msgData.Data[idx])
			}
		} else {
			for idx := range msgData.Data {
				w.UpdateDocument(msgData.Data[idx])
			}
		}
	}
}
func (w *JobWorker) Stop(ctx context.Context) error {
	w.log.Debug("JobWorker stop....")
	return w.KafkaReader.Close()
}

func (w *JobWorker) indexDocument(d map[string]interface{}) error {
	reviewID := fmt.Sprintf("%v", d["review_id"])
	resp, err := w.esClient.Index(w.esClient.index).
		Id(reviewID).
		Document(d).
		Do(context.Background())
	if err != nil {
		w.log.Errorf("Indexing failed: %v", err)
		return err
	}
	w.log.Infof("Indexed document %s: %v", reviewID, resp.Result)
	return nil
}

func (w *JobWorker) UpdateDocument(d map[string]interface{}) error {
	reviewID := fmt.Sprintf("%v", d["review_id"])
	resp, err := w.esClient.Update(w.esClient.index, reviewID).
		Doc(d).
		Do(context.Background())
	if err != nil {
		w.log.Errorf("updating document failed, err:%v\n", err)
		return err
	}
	w.log.Debugf("Updated document: %v", resp)
	return nil
}
