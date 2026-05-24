package public

import (
	"fmt"
	"os"
)

const (
	ValidatorKey        = "ValidatorKey"
	TranslatorKey       = "TranslatorKey"
	AdminSessionInfoKey = "AdminSessionInfoKey"

	LoadTypeHTTP = 0
	LoadTypeTCP  = 1
	LoadTypeGRPC = 2

	HTTPRuleTypePrefixURL = 0
	HTTPRuleTypeDomain    = 1

	//flow_counter_store
	RedisFlowDayKey  = "flow_day_count"
	RedisFlowHourKey = "flow_hour_count"

	//flow_limit && http_flow_limit function app&server's name or prefix
	FlowTotal         = "flow_total"
	FlowServicePrefix = "flow_service_"
	FlowAppPrefix     = "flow_app_"

	//distributed limter prefix
	DistributedLimiterPrefix = "dist_limiter_"

	JwtExpires = 60 * 60

	//middleware context key
	ServiceDetailContextKey = "service"
)

func GetJwtSignKey() string {
	key := os.Getenv("JWT_SIGN_KEY")
	if key == "" {
		fmt.Fprintf(os.Stderr, "fatal: JWT_SIGN_KEY is not set. Generate one with: openssl rand -base64 32
")
		os.Exit(1)
	}
	return key
}

var (
	LoadTypeMap = map[int]string{
		LoadTypeHTTP: "HTTP",
		LoadTypeTCP:  "TCP",
		LoadTypeGRPC: "GRPC",
	}
)
