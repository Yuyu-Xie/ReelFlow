package video

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/Yuyu-Xie/ReelFlow/internal/apierror"
	"github.com/Yuyu-Xie/ReelFlow/internal/middleware/rabbitmq"
	rediscache "github.com/Yuyu-Xie/ReelFlow/internal/middleware/redis"

	"gorm.io/gorm"
)

type VideoService struct {
	repo         *VideoRepository
	cache        *rediscache.Client
	cacheTTL     time.Duration
	popularityMQ *rabbitmq.PopularityMQ
}
