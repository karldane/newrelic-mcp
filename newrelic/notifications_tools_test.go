package newrelic

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestListNotificationChannelsToolEmptyResponse(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := map[string]interface{}{
			"data": map[string]interface{}{
				"actor": map[string]interface{}{
					"account": map[string]interface{}{},
				},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)
	ctx := context.Background()
	result, err := server.ExecuteTool(ctx, "list_notification_channels", map[string]interface{}{
		"account_id": "12345",
	})
	if err != nil {
		t.Fatalf("list_notification_channels failed: %v", err)
	}
	if !contains(result.RawText, "No notification channels found") {
		t.Errorf("Expected 'No notification channels found', got: %s", result.RawText)
	}
}

func TestListNotificationChannelsToolAccountDetectionFailure(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{
			"actor": map[string]interface{}{"accounts": []interface{}{}},
		}})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)
	_, err := server.ExecuteTool(context.Background(), "list_notification_channels", nil)
	if err == nil || !contains(err.Error(), "failed to get account ID") {
		t.Fatalf("expected account detection failure, got %v", err)
	}
}

func TestListNotificationChannelsTool(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := map[string]interface{}{
			"data": map[string]interface{}{
				"actor": map[string]interface{}{
					"account": map[string]interface{}{
						"aiNotifications": map[string]interface{}{
							"channels": map[string]interface{}{
								"entities": []map[string]interface{}{
									{"id": "c1", "name": "Slack Alerts"},
									{"id": "c2", "name": "Email Alerts"},
								},
								"totalCount": float64(2),
							},
						},
					},
				},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)
	ctx := context.Background()
	result, err := server.ExecuteTool(ctx, "list_notification_channels", map[string]interface{}{
		"account_id": "12345",
	})

	if err != nil {
		t.Fatalf("list_notification_channels failed: %v", err)
	}
	if !contains(result.RawText, "Slack Alerts") {
		t.Errorf("Expected 'Slack Alerts' in result, got: %s", result.RawText)
	}
	if !contains(result.RawText, "Email Alerts") {
		t.Errorf("Expected 'Email Alerts' in result, got: %s", result.RawText)
	}
}

func TestListNotificationChannelsToolNoResults(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := map[string]interface{}{
			"data": map[string]interface{}{
				"actor": map[string]interface{}{
					"account": map[string]interface{}{
						"aiNotifications": map[string]interface{}{
							"channels": map[string]interface{}{
								"entities": []interface{}{},
							},
						},
					},
				},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)
	ctx := context.Background()
	result, err := server.ExecuteTool(ctx, "list_notification_channels", map[string]interface{}{
		"account_id": "12345",
	})
	if err != nil {
		t.Fatalf("list_notification_channels failed: %v", err)
	}
	if !contains(result.RawText, "No notification channels found") {
		t.Errorf("Expected 'No notification channels found', got: %s", result.RawText)
	}
}

func TestListNotificationChannelsReturnsGraphQLErrorWhenResponseHasData(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data":   map[string]interface{}{"actor": map[string]interface{}{"account": map[string]interface{}{}}},
			"errors": []map[string]interface{}{{"message": "channel failure"}},
		})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)
	_, err := server.ExecuteTool(context.Background(), "list_notification_channels", map[string]interface{}{"account_id": "12345"})
	if err == nil || !contains(err.Error(), "channel failure") {
		t.Fatalf("expected GraphQL error, got %v", err)
	}
}

func TestListDestinationsTool(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := map[string]interface{}{
			"data": map[string]interface{}{
				"actor": map[string]interface{}{
					"account": map[string]interface{}{
						"aiNotifications": map[string]interface{}{
							"destinations": map[string]interface{}{
								"entities": []map[string]interface{}{
									{"id": "d1", "name": "Slack Workspace", "type": "SLACK"},
								},
								"totalCount": float64(1),
							},
						},
					},
				},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)
	ctx := context.Background()
	result, err := server.ExecuteTool(ctx, "list_destinations", map[string]interface{}{
		"account_id": "12345",
	})

	if err != nil {
		t.Fatalf("list_destinations failed: %v", err)
	}
	if !contains(result.RawText, "Slack Workspace") {
		t.Errorf("Expected 'Slack Workspace' in result, got: %s", result.RawText)
	}
}

func TestListDestinationsToolNoResults(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := map[string]interface{}{
			"data": map[string]interface{}{
				"actor": map[string]interface{}{
					"account": map[string]interface{}{
						"aiNotifications": map[string]interface{}{},
					},
				},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)
	ctx := context.Background()
	result, err := server.ExecuteTool(ctx, "list_destinations", map[string]interface{}{
		"account_id": "12345",
	})
	if err != nil {
		t.Fatalf("list_destinations should not error on empty: %v", err)
	}
	if !contains(result.RawText, "No destinations found") {
		t.Errorf("Expected 'No destinations found', got: %s", result.RawText)
	}
}

func TestCreateSlackChannelWriteEnabled(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": map[string]interface{}{
				"aiNotificationsCreateChannel": map[string]interface{}{
					"channel": map[string]interface{}{
						"id":   "chan-new",
						"name": "Slack Channel",
					},
				},
			},
		})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	ctx := context.Background()
	result, err := server.ExecuteTool(ctx, "create_slack_channel", map[string]interface{}{
		"name":             "Slack Channel",
		"destination_id":   "dest-1",
		"slack_channel_id": "C12345",
		"product":          "ALERTS",
		"account_id":       "12345",
	})

	if err != nil {
		t.Fatalf("create_slack_channel failed: %v", err)
	}
	if !contains(result.RawText, "Created Slack channel") {
		t.Errorf("Expected 'Created Slack channel' in result, got: %s", result.RawText)
	}
}

func TestCreateSlackChannelWriteDisabled(t *testing.T) {
	server := NewServer("test-key")
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "create_slack_channel", map[string]interface{}{
		"name":             "Slack Channel",
		"destination_id":   "dest-1",
		"slack_channel_id": "C12345",
		"product":          "ALERTS",
		"account_id":       "12345",
	})
	if err == nil {
		t.Fatal("Expected error for write tool with writeEnabled=false")
	}
}

func TestCreateSlackChannelMissingParams(t *testing.T) {
	server := NewServer("test-key", true)
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "create_slack_channel", map[string]interface{}{
		"account_id": "12345",
	})
	if err == nil {
		t.Fatal("Expected error for missing params")
	}
}

func TestCreateEmailChannelWriteEnabled(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": map[string]interface{}{
				"aiNotificationsCreateChannel": map[string]interface{}{
					"channel": map[string]interface{}{
						"id":   "chan-email",
						"name": "Email Channel",
					},
				},
			},
		})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	ctx := context.Background()
	result, err := server.ExecuteTool(ctx, "create_email_channel", map[string]interface{}{
		"name":           "Email Channel",
		"destination_id": "dest-2",
		"product":        "ALERTS",
		"account_id":     "12345",
	})

	if err != nil {
		t.Fatalf("create_email_channel failed: %v", err)
	}
	if !contains(result.RawText, "Created email channel") {
		t.Errorf("Expected 'Created email channel' in result, got: %s", result.RawText)
	}
}

func TestCreateEmailChannelWriteDisabled(t *testing.T) {
	server := NewServer("test-key")
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "create_email_channel", map[string]interface{}{
		"name":           "Email Channel",
		"destination_id": "dest-2",
		"product":        "ALERTS",
		"account_id":     "12345",
	})
	if err == nil {
		t.Fatal("Expected error for write tool with writeEnabled=false")
	}
}

func TestCreateEmailChannelMissingParams(t *testing.T) {
	server := NewServer("test-key", true)
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "create_email_channel", map[string]interface{}{
		"name":       "Email Channel",
		"product":    "ALERTS",
		"account_id": "12345",
	})
	if err == nil {
		t.Fatal("Expected error for missing destination_id")
	}
}

func TestDeleteNotificationChannelWriteEnabled(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": map[string]interface{}{
				"aiNotificationsDeleteChannel": map[string]interface{}{
					"ids": []string{"chan-1"},
				},
			},
		})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	ctx := context.Background()
	result, err := server.ExecuteTool(ctx, "delete_notification_channel", map[string]interface{}{
		"channel_id": "chan-1",
		"account_id": "12345",
	})

	if err != nil {
		t.Fatalf("delete_notification_channel failed: %v", err)
	}
	if !contains(result.RawText, "Deleted notification channel") {
		t.Errorf("Expected 'Deleted notification channel' in result, got: %s", result.RawText)
	}
}

func TestDeleteNotificationChannelWriteDisabled(t *testing.T) {
	server := NewServer("test-key")
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "delete_notification_channel", map[string]interface{}{
		"channel_id": "chan-1",
		"account_id": "12345",
	})
	if err == nil {
		t.Fatal("Expected error for write tool with writeEnabled=false")
	}
}

func TestCreateSlackChannelAPIError(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": map[string]interface{}{
				"aiNotificationsCreateChannel": map[string]interface{}{
					"channel": nil,
					"errors": []map[string]interface{}{
						{"type": "VALIDATION_ERROR", "description": "Invalid channel config"},
					},
				},
			},
		})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "create_slack_channel", map[string]interface{}{
		"name":             "Slack Channel",
		"destination_id":   "dest-1",
		"slack_channel_id": "C12345",
		"product":          "ALERTS",
		"account_id":       "12345",
	})
	if err == nil {
		t.Fatal("Expected error for API error response")
	}
}

func TestCreateSlackChannelTopLevelGraphQLErrorHasUncertainOutcome(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": map[string]interface{}{
				"aiNotificationsCreateChannel": map[string]interface{}{"channel": map[string]interface{}{"id": "chan-1"}},
			},
			"errors": []map[string]interface{}{{"message": "response transport failure after mutation"}},
		})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	_, err := server.ExecuteTool(context.Background(), "create_slack_channel", map[string]interface{}{
		"name": "Slack Channel", "destination_id": "dest-1", "slack_channel_id": "C12345",
		"product": "ALERTS", "account_id": "12345",
	})
	if err == nil || !contains(err.Error(), "outcome is uncertain") || !contains(err.Error(), "do not retry") {
		t.Fatalf("expected explicit uncertain mutation outcome, got %v", err)
	}
}

func TestCreateEmailChannelAPIError(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": map[string]interface{}{
				"aiNotificationsCreateChannel": map[string]interface{}{
					"channel": nil,
					"errors": []map[string]interface{}{
						{"type": "VALIDATION_ERROR", "description": "Invalid email config"},
					},
				},
			},
		})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "create_email_channel", map[string]interface{}{
		"name":           "Email Channel",
		"destination_id": "dest-2",
		"product":        "ALERTS",
		"account_id":     "12345",
	})
	if err == nil {
		t.Fatal("Expected error for API error response")
	}
}

func TestDeleteNotificationChannelAPIError(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"data": map[string]interface{}{
				"aiNotificationsDeleteChannel": map[string]interface{}{
					"ids": nil,
					"errors": []map[string]interface{}{
						{"type": "NOT_FOUND", "description": "Channel not found"},
					},
				},
			},
		})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "delete_notification_channel", map[string]interface{}{
		"channel_id": "bad-id",
		"account_id": "12345",
	})
	if err == nil {
		t.Fatal("Expected error for API error response")
	}
}

func TestDeleteNotificationChannelMissingID(t *testing.T) {
	server := NewServer("test-key", true)
	ctx := context.Background()
	_, err := server.ExecuteTool(ctx, "delete_notification_channel", map[string]interface{}{
		"account_id": "12345",
	})
	if err == nil {
		t.Fatal("Expected error for missing channel_id")
	}
}

func TestCreateSlackChannelUsesChannelInput(t *testing.T) {
	var captured capturedGraphQLRequest
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"aiNotificationsCreateChannel": map[string]interface{}{
			"channel": map[string]interface{}{"id": "slack-channel", "name": "Ops \"critical\""}, "errors": []interface{}{},
		}}})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	result, err := server.ExecuteTool(context.Background(), "create_slack_channel", map[string]interface{}{
		"name": "Ops \"critical\"", "destination_id": "dest-1", "slack_channel_id": "C123", "account_id": "12345",
	})
	if err != nil {
		t.Fatalf("create_slack_channel failed: %v", err)
	}
	if !contains(result.RawText, "slack-channel") || !contains(captured.Query, "aiNotificationsCreateChannel(accountId: $accountId, channel: $channel)") {
		t.Fatalf("output=%q query=%s", result.RawText, captured.Query)
	}
	channel, _ := captured.Variables["channel"].(map[string]interface{})
	properties, _ := channel["properties"].([]interface{})
	if channel["name"] != "Ops \"critical\"" || channel["destinationId"] != "dest-1" || channel["type"] != "SLACK" || len(properties) != 1 {
		t.Fatalf("channel variable = %#v, want typed Slack channel input", channel)
	}
	property, _ := properties[0].(map[string]interface{})
	if property["key"] != "channelId" || property["value"] != "C123" {
		t.Fatalf("channel properties = %#v, want the documented channelId property", properties)
	}
}

func TestCreateNotificationChannelRejectsConstraintErrorWithoutDescription(t *testing.T) {
	var captured capturedGraphQLRequest
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"aiNotificationsCreateChannel": map[string]interface{}{
			"channel": map[string]interface{}{"id": "channel-1", "name": "Ops"},
			"error":   map[string]interface{}{"__typename": "AiNotificationsConstraintsError", "constraints": []interface{}{map[string]interface{}{"name": "destinationId", "dependencies": []interface{}{"destination"}}}},
			"errors":  []interface{}{},
		}}})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	_, err := server.ExecuteTool(context.Background(), "create_slack_channel", map[string]interface{}{
		"name": "Ops", "destination_id": "dest-1", "slack_channel_id": "C123", "account_id": "12345",
	})
	if err == nil {
		t.Fatal("create_slack_channel reported success despite an application constraint error")
	}
	if !contains(err.Error(), "API error") {
		t.Fatalf("create_slack_channel error = %v, want explicit application-error failure", err)
	}
	for _, fragment := range []string{"error {", "AiNotificationsConstraintsError", "constraints { name dependencies }"} {
		if !contains(captured.Query, fragment) {
			t.Fatalf("create channel query lacks schema-backed error selection %q: %s", fragment, captured.Query)
		}
	}
}

func TestCreateEmailChannelUsesChannelInput(t *testing.T) {
	var captured capturedGraphQLRequest
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"aiNotificationsCreateChannel": map[string]interface{}{
			"channel": map[string]interface{}{"id": "email-channel", "name": "On call"}, "errors": []interface{}{},
		}}})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	result, err := server.ExecuteTool(context.Background(), "create_email_channel", map[string]interface{}{
		"name": "On call", "destination_id": "dest-2", "account_id": "12345",
	})
	if err != nil {
		t.Fatalf("create_email_channel failed: %v", err)
	}
	if !contains(result.RawText, "email-channel") || !contains(captured.Query, "aiNotificationsCreateChannel(accountId: $accountId, channel: $channel)") {
		t.Fatalf("output=%q query=%s", result.RawText, captured.Query)
	}
	channel, _ := captured.Variables["channel"].(map[string]interface{})
	if channel["type"] != "EMAIL" || channel["destinationId"] != "dest-2" || channel["properties"] == nil {
		t.Fatalf("channel variable = %#v, want typed Email channel input", channel)
	}
}

func TestCreateWebhookChannelUsesTypedChannelInput(t *testing.T) {
	var captured capturedGraphQLRequest
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"aiNotificationsCreateChannel": map[string]interface{}{
			"channel": map[string]interface{}{"id": "webhook-channel", "name": "Webhook"}, "errors": []interface{}{},
		}}})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	result, err := server.ExecuteTool(context.Background(), "create_webhook_channel", map[string]interface{}{
		"name": "Webhook", "destination_id": "dest-3", "payload": `{"message":"{{issueTitle}}"}`, "account_id": "12345",
	})
	if err != nil {
		t.Fatalf("create_webhook_channel failed: %v", err)
	}
	if !contains(result.RawText, "webhook-channel") || !contains(captured.Query, "aiNotificationsCreateChannel(accountId: $accountId, channel: $channel)") {
		t.Fatalf("output=%q query=%s", result.RawText, captured.Query)
	}
	channel, _ := captured.Variables["channel"].(map[string]interface{})
	properties, _ := channel["properties"].([]interface{})
	if channel["type"] != "WEBHOOK" || len(properties) != 1 {
		t.Fatalf("channel variable = %#v, want typed webhook channel input", channel)
	}
	property, _ := properties[0].(map[string]interface{})
	if property["key"] != "payload" || property["value"] != `{"message":"{{issueTitle}}"}` {
		t.Fatalf("webhook properties = %#v", properties)
	}
}

func TestDeleteNotificationChannelUsesChannelId(t *testing.T) {
	var captured capturedGraphQLRequest
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Errorf("decode GraphQL request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"aiNotificationsDeleteChannel": map[string]interface{}{
			"ids": []interface{}{"channel-1"}, "errors": []interface{}{},
		}}})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL, true)
	result, err := server.ExecuteTool(context.Background(), "delete_notification_channel", map[string]interface{}{
		"channel_id": "channel-1", "account_id": "12345",
	})
	if err != nil {
		t.Fatalf("delete_notification_channel failed: %v", err)
	}
	if !contains(result.RawText, "channel-1") || !contains(captured.Query, "aiNotificationsDeleteChannel(accountId: $accountId, channelId: $channelId)") {
		t.Fatalf("output=%q query=%s", result.RawText, captured.Query)
	}
	for _, fragment := range []string{"error { ...AiNotificationsErrorDetails }", "errors { ...AiNotificationsErrorDetails }", "AiNotificationsConstraintsError"} {
		if !contains(captured.Query, fragment) {
			t.Fatalf("delete notification channel query lacks union error selection %q: %s", fragment, captured.Query)
		}
	}
	if captured.Variables["channelId"] != "channel-1" {
		t.Fatalf("channelId variable = %#v", captured.Variables["channelId"])
	}
}

func TestListNotificationChannelsExposesTotalCount(t *testing.T) {
	mockNR := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"data": map[string]interface{}{"actor": map[string]interface{}{
			"account": map[string]interface{}{"aiNotifications": map[string]interface{}{"channels": map[string]interface{}{
				"entities": []interface{}{map[string]interface{}{"id": "channel-1", "name": "Ops", "type": "SLACK"}}, "totalCount": float64(7),
			}}},
		}}})
	}))
	defer mockNR.Close()

	server := NewServerWithEndpoint("test-key", mockNR.URL)
	result, err := server.ExecuteTool(context.Background(), "list_notification_channels", map[string]interface{}{"account_id": "12345"})
	if err != nil {
		t.Fatalf("list_notification_channels failed: %v", err)
	}
	if !contains(result.RawText, "Total count: 7") {
		t.Fatalf("output = %q, want advertised total count", result.RawText)
	}
}
