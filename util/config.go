/*
 * Copyright 2024 InfAI (CC SES)
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *    http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package util

import (
	"github.com/SENERGY-Platform/go-service-base/config-hdl"
	"github.com/y-du/go-log-level/level"
	"reflect"
)

const (
	EventMsgRelayHdlInMemory   = "in-memory"
	EventMsgRelayHdlPersistent = "persistent"
)

type CloudMqttClientConfig struct {
	Server            string `json:"server" env_var:"CLOUD_MQTT_SERVER"`
	KeepAlive         int64  `json:"keep_alive" env_var:"CLOUD_MQTT_KEEP_ALIVE"`
	PingTimeout       int64  `json:"ping_timeout" env_var:"CLOUD_MQTT_PING_TIMEOUT"`
	ConnectTimeout    int64  `json:"connect_timeout" env_var:"CLOUD_MQTT_CONNECT_TIMEOUT"`
	ConnectRetryDelay int64  `json:"connect_retry_delay" env_var:"CLOUD_MQTT_CONNECT_RETRY_DELAY"`
	MaxReconnectDelay int64  `json:"max_reconnect_delay" env_var:"CLOUD_MQTT_MAX_RECONNECT_DELAY"`
	WaitTimeout       int64  `json:"wait_timeout" env_var:"CLOUD_MQTT_WAIT_TIMEOUT"`
	PublishQOSLevel   byte   `json:"publish_qos_level" env_var:"CLOUD_PUBLISH_QOS_LEVEL"`
	SubscribeQOSLevel byte   `json:"subscribe_qos_level" env_var:"CLOUD_SUBSCRIBE_QOS_LEVEL"`
}

type LocalMqttClientConfig struct {
	Server            string `json:"server" env_var:"LOCAL_MQTT_SERVER"`
	KeepAlive         int64  `json:"keep_alive" env_var:"LOCAL_MQTT_KEEP_ALIVE"`
	PingTimeout       int64  `json:"ping_timeout" env_var:"LOCAL_MQTT_PING_TIMEOUT"`
	ConnectTimeout    int64  `json:"connect_timeout" env_var:"LOCAL_MQTT_CONNECT_TIMEOUT"`
	ConnectRetryDelay int64  `json:"connect_retry_delay" env_var:"LOCAL_MQTT_CONNECT_RETRY_DELAY"`
	MaxReconnectDelay int64  `json:"max_reconnect_delay" env_var:"LOCAL_MQTT_MAX_RECONNECT_DELAY"`
	WaitTimeout       int64  `json:"wait_timeout" env_var:"LOCAL_MQTT_WAIT_TIMEOUT"`
	QOSLevel          byte   `json:"qos_level" env_var:"LOCAL_MQTT_QOS_LEVEL"`
}

type HttpClientConfig struct {
	LocalDmBaseUrl  string `json:"local_dm_base_url" env_var:"LOCAL_DM_BASE_URL"`
	LocalCmBaseUrl  string `json:"local_cm_base_url" env_var:"LOCAL_CM_BASE_URL"`
	CloudApiBaseUrl string `json:"cloud_api_base_url" env_var:"CLOUD_API_BASE_URL"`
	LocalTimeout    int64  `json:"local_timeout" env_var:"HTTP_LOCAL_TIMEOUT"`
	CloudTimeout    int64  `json:"cloud_timeout" env_var:"HTTP_CLOUD_TIMEOUT"`
}

type CloudHandlerConfig struct {
	AttributeOrigin  string `json:"attribute_origin" env_var:"CH_ATTRIBUTE_ORIGIN"`
	SyncInterval     int64  `json:"sync_interval" env_var:"CH_SYNC_INTERVAL"`
	NetworkInitDelay int64  `json:"network_init_delay" env_var:"CH_NETWORK_INIT_DELAY"`
}

type LocalDeviceHandlerConfig struct {
	IDPrefix        string `json:"id_prefix" env_var:"LDH_ID_PREFIX"`
	RefreshInterval int64  `json:"refresh_interval" env_var:"LDH_REFRESH_INTERVAL"`
}

type RelayHandlerConfig struct {
	MessageBuffer                       int    `json:"message_buffer" env_var:"RH_MESSAGE_BUFFER"`
	EventMessageBuffer                  int    `json:"event_message_buffer" env_var:"RH_EVENT_MESSAGE_BUFFER"`
	EventMessageHandlerType             string `json:"event_message_handler_type" env_var:"RH_EVENT_MESSAGE_HANDLER_TYPE"`
	EventMessagePersistentWorkspacePath string `json:"event_message_persistent_workspace_path" env_var:"RH_EVENT_MESSAGE_PERSISTENT_WORKSPACE_PATH"`
	EventMessagePersistentStorageSize   string `json:"event_message_persistent_storage_size" env_var:"RH_EVENT_MESSAGE_PERSISTENT_STORAGE_SIZE"`
	EventMessagePersistentReadLimit     int    `json:"event_message_persistent_read_limit" env_var:"RH_EVENT_MESSAGE_PERSISTENT_READ_LIMIT"`
	MaxDeviceCmdAge                     int64  `json:"max_device_cmd_age" env_var:"RH_MAX_DEVICE_CMD_AGE"`
	MaxDeviceEventAge                   int64  `json:"max_device_event_age" env_var:"RH_MAX_DEVICE_EVENT_AGE"`
}

type LoggerConfig struct {
	Level        level.Level `json:"level" env_var:"LOGGER_LEVEL"`
	Utc          bool        `json:"utc" env_var:"LOGGER_UTC"`
	Path         string      `json:"path" env_var:"LOGGER_PATH"`
	FileName     string      `json:"file_name" env_var:"LOGGER_FILE_NAME"`
	Terminal     bool        `json:"terminal" env_var:"LOGGER_TERMINAL"`
	Microseconds bool        `json:"microseconds" env_var:"LOGGER_MICROSECONDS"`
	Prefix       string      `json:"prefix" env_var:"LOGGER_PREFIX"`
}

type DebouncerConfig struct {
	PersistencePath               string `json:"persistence_path" env_var:"DEBOUNCER_PERSISTENCE_PATH"`
	RefreshDebounceConfigInterval string `json:"refresh_debounce_config_interval" env_var:"DEBOUNCER_REFRESH_DEBOUNCE_CONFIG_INTERVAL"`
}

type HealthReporterConfig struct {
	ModuleManagerBaseUrl string `json:"module_manager_base_url" env_var:"HR_MM_BASE_URL"`
	// CoreHealthUrl is the core-manager's health route on the gateway; CoreHealthDeprecatedUrl the route of
	// installers before v0.40.0, asked when CoreHealthUrl answers 404 or 403.
	CoreHealthUrl           string `json:"core_health_url" env_var:"HR_CORE_HEALTH_URL"`
	CoreHealthDeprecatedUrl string `json:"core_health_deprecated_url" env_var:"HR_CORE_HEALTH_DEPRECATED_URL"`
	CheckInterval           int64  `json:"check_interval" env_var:"HR_CHECK_INTERVAL"`
	HeartbeatInterval       int64  `json:"heartbeat_interval" env_var:"HR_HEARTBEAT_INTERVAL"`
	UpdateRunningTimeout    int64  `json:"update_running_timeout" env_var:"HR_UPDATE_RUNNING_TIMEOUT"`
}

type Config struct {
	Logger             LoggerConfig             `json:"logger" env_var:"LOGGER_CONFIG"`
	CloudMqttClient    CloudMqttClientConfig    `json:"cloud_mqtt_client" env_var:"CLOUD_MQTT_CLIENT_CONFIG"`
	LocalMqttClient    LocalMqttClientConfig    `json:"local_mqtt_client" env_var:"LOCAL_MQTT_CLIENT_CONFIG"`
	HttpClient         HttpClientConfig         `json:"http_client" env_var:"HTTP_CLIENT_CONFIG"`
	CloudHandler       CloudHandlerConfig       `json:"cloud_handler" env_var:"CLOUD_HANDLER_CONFIG"`
	LocalDeviceHandler LocalDeviceHandlerConfig `json:"local_device_handler" env_var:"LOCAL_DEVICE_HANDLER_CONFIG"`
	RelayHandler       RelayHandlerConfig       `json:"relay_handler" env_var:"RELAY_HANDLER_CONFIG"`
	MGWDeploymentID    string                   `json:"mgw_deployment_id" env_var:"MGW_DID"`
	MQTTLog            bool                     `json:"mqtt_log" env_var:"MQTT_LOG"`
	MQTTDebugLog       bool                     `json:"mqtt_debug_log" env_var:"MQTT_DEBUG_LOG"`
	DebouncerConfig    DebouncerConfig          `json:"debouncer_config" env_var:"DEBOUNCER_CONFIG"`
	HealthReporter     HealthReporterConfig     `json:"health_reporter" env_var:"HEALTH_REPORTER_CONFIG"`
}

var defaultCloudMqttClientConfig = CloudMqttClientConfig{
	KeepAlive:         30000000000, // 30s
	PingTimeout:       10000000000, // 10s
	ConnectTimeout:    30000000000, // 30s
	ConnectRetryDelay: 30000000000, // 30s
	MaxReconnectDelay: 60000000000, // 1m
	WaitTimeout:       30000000000, // 30s
	PublishQOSLevel:   0,
	SubscribeQOSLevel: 2,
}

var defaultLocalMqttClientConfig = LocalMqttClientConfig{
	KeepAlive:         30000000000, // 30s
	PingTimeout:       10000000000, // 10s
	ConnectTimeout:    30000000000, // 30s
	ConnectRetryDelay: 30000000000, // 30s
	MaxReconnectDelay: 30000000000, // 30s
	WaitTimeout:       5000000000,  // 5s
	QOSLevel:          2,
}

func NewConfig(path string) (*Config, error) {
	cfg := Config{
		Logger: LoggerConfig{
			Level:        level.Warning,
			Utc:          true,
			Microseconds: true,
			Terminal:     true,
		},
		CloudMqttClient: defaultCloudMqttClientConfig,
		LocalMqttClient: defaultLocalMqttClientConfig,
		HttpClient: HttpClientConfig{
			LocalTimeout: 10000000000, // 10s
			CloudTimeout: 30000000000, // 30s
		},
		CloudHandler: CloudHandlerConfig{
			AttributeOrigin:  "dcc",
			SyncInterval:     1800000000000, // 30m
			NetworkInitDelay: 10000000000,   // 10s
		},
		LocalDeviceHandler: LocalDeviceHandlerConfig{
			RefreshInterval: 5000000000, // 5s
		},
		RelayHandler: RelayHandlerConfig{
			MessageBuffer:                       50000,
			EventMessageHandlerType:             EventMsgRelayHdlInMemory,
			EventMessageBuffer:                  100000,
			EventMessagePersistentWorkspacePath: "/opt/connector/event-data",
			EventMessagePersistentStorageSize:   "4GB",
			EventMessagePersistentReadLimit:     100,
			MaxDeviceCmdAge:                     30000000000,  // 30s
			MaxDeviceEventAge:                   300000000000, // 5m
		},
		DebouncerConfig: DebouncerConfig{
			PersistencePath:               "/opt/connector/event-data/debounce.sqlite",
			RefreshDebounceConfigInterval: "1m",
		},
		HealthReporter: HealthReporterConfig{
			CheckInterval:        60000000000,   // 1m
			HeartbeatInterval:    300000000000,  // 5m
			UpdateRunningTimeout: 3600000000000, // 1h
		},
	}
	err := config_hdl.Load(&cfg, nil, []config_hdl.EnvTypeParser{levelEnvTypeParser}, nil, path)
	return &cfg, err
}

func levelEnvTypeParser() (reflect.Type, config_hdl.EnvParser) {
	return reflect.TypeOf(level.Off), func(_ reflect.Type, val string, _ []string, _ map[string]string) (any, error) {
		return level.Parse(val)
	}
}
