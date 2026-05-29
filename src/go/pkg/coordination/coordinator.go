package coordination

import (
	"context"
	"log/slog"
	"sort"
	"time"

	"github.com/bpolina537/lab14/src/go/pkg/models"
	clientv3 "go.etcd.io/etcd/client/v3"
)

type Coordinator interface {
	Assign(ctx context.Context, sources []models.Source) ([]models.Source, error)
	Close() error
}

type StaticCoordinator struct {
	shardIndex int
	shardCount int
}

func NewStaticCoordinator(shardIndex int, shardCount int) *StaticCoordinator {
	return &StaticCoordinator{shardIndex: shardIndex, shardCount: shardCount}
}

func (c *StaticCoordinator) Assign(_ context.Context, sources []models.Source) ([]models.Source, error) {
	assigned := make([]models.Source, 0)
	for index, source := range sources {
		if index%c.shardCount == c.shardIndex {
			assigned = append(assigned, source)
		}
	}
	return assigned, nil
}

func (c *StaticCoordinator) Close() error {
	return nil
}

type EtcdCoordinator struct {
	client     *clientv3.Client
	instanceID string
	keyPrefix  string
	leaseTTL   time.Duration
	logger     *slog.Logger
	cancel     context.CancelFunc
}

func NewEtcdCoordinator(endpoints []string, instanceID string, keyPrefix string, leaseTTL time.Duration, logger *slog.Logger) (*EtcdCoordinator, error) {
	client, err := clientv3.New(clientv3.Config{
		Endpoints:   endpoints,
		DialTimeout: 5 * time.Second,
	})
	if err != nil {
		return nil, err
	}
	return &EtcdCoordinator{
		client:     client,
		instanceID: instanceID,
		keyPrefix:  keyPrefix,
		leaseTTL:   leaseTTL,
		logger:     logger,
	}, nil
}

func (c *EtcdCoordinator) Assign(ctx context.Context, sources []models.Source) ([]models.Source, error) {
	if c.cancel == nil {
		if err := c.register(ctx); err != nil {
			return nil, err
		}
	}
	resp, err := c.client.Get(ctx, c.keyPrefix, clientv3.WithPrefix())
	if err != nil {
		return nil, err
	}
	instances := make([]string, 0, len(resp.Kvs))
	for _, kv := range resp.Kvs {
		instances = append(instances, string(kv.Value))
	}
	sort.Strings(instances)
	if len(instances) == 0 {
		instances = append(instances, c.instanceID)
	}
	ownIndex := 0
	for index, id := range instances {
		if id == c.instanceID {
			ownIndex = index
			break
		}
	}
	assigned := make([]models.Source, 0)
	for index, source := range sources {
		if index%len(instances) == ownIndex {
			assigned = append(assigned, source)
		}
	}
	return assigned, nil
}

func (c *EtcdCoordinator) register(ctx context.Context) error {
	lease, err := c.client.Grant(ctx, int64(c.leaseTTL.Seconds()))
	if err != nil {
		return err
	}
	key := c.keyPrefix + c.instanceID
	if _, err := c.client.Put(ctx, key, c.instanceID, clientv3.WithLease(lease.ID)); err != nil {
		return err
	}
	keepAliveCtx, cancel := context.WithCancel(context.Background())
	c.cancel = cancel
	ch, err := c.client.KeepAlive(keepAliveCtx, lease.ID)
	if err != nil {
		cancel()
		c.cancel = nil
		return err
	}
	go func() {
		for response := range ch {
			if response == nil {
				c.logger.Warn("etcd lease keepalive channel closed", "instance_id", c.instanceID)
				return
			}
		}
	}()
	return nil
}

func (c *EtcdCoordinator) Close() error {
	if c.cancel != nil {
		c.cancel()
	}
	return c.client.Close()
}
