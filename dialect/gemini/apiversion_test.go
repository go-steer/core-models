// Copyright 2026 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package gemini_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"google.golang.org/genai"

	"github.com/go-steer/core-models/dialect/gemini"
	"github.com/go-steer/core-models/llm"
)

// TestAPIVersionPath: genai v1.78 moved the Developer API's default from
// v1beta to v1. The adapter keeps v1beta unless GOOGLE_GENAI_API_VERSION
// says otherwise, and leaves Vertex AI on genai's v1beta1.
func TestAPIVersionPath(t *testing.T) {
	for _, tc := range []struct {
		name, env, wantPrefix string
		vertex                bool
	}{
		{name: "developer API default", wantPrefix: "/v1beta/models/"},
		{name: "developer API opts in to v1", env: "v1", wantPrefix: "/v1/models/"},
		{name: "vertex AI unchanged", vertex: true, wantPrefix: "/v1beta1/projects/"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("GOOGLE_GENAI_API_VERSION", tc.env)
			s := &server{steps: []func(http.ResponseWriter, *http.Request){jsonReply(http.StatusOK, answer)}}
			var c *gemini.Client
			if tc.vertex {
				c = vertexClient(t, s, gemini.BuiltinTools{})
			} else {
				c = apiClient(t, s, gemini.Options{})
			}
			req := &llm.Request{Contents: []*genai.Content{genai.NewContentFromText("hi", genai.RoleUser)}}
			if _, err := collect(t, c.Model("gemini-3.6-flash"), context.Background(), req, false); err != nil {
				t.Fatal(err)
			}
			if got := s.paths[0]; !strings.HasPrefix(got, tc.wantPrefix) {
				t.Errorf("path = %q, want prefix %q", got, tc.wantPrefix)
			}
		})
	}
}

// TestThinkingIsFittedOnTheWire: a budget on Gemini 4 reaches the API as
// a thinking level, with no thinkingBudget field.
func TestThinkingIsFittedOnTheWire(t *testing.T) {
	s := &server{steps: []func(http.ResponseWriter, *http.Request){jsonReply(http.StatusOK, answer)}}
	c := apiClient(t, s, gemini.Options{})
	req := &llm.Request{
		Contents: []*genai.Content{genai.NewContentFromText("hi", genai.RoleUser)},
		Config:   &genai.GenerateContentConfig{ThinkingConfig: &genai.ThinkingConfig{ThinkingBudget: genai.Ptr[int32](0)}},
	}
	if _, err := collect(t, c.Model("gemini-4-neon"), context.Background(), req, false); err != nil {
		t.Fatal(err)
	}
	gc, _ := s.bodies[0]["generationConfig"].(map[string]any)
	tc, _ := gc["thinkingConfig"].(map[string]any)
	if tc["thinkingLevel"] != "LOW" || tc["thinkingBudget"] != nil {
		t.Errorf("thinkingConfig on the wire = %v, want {thinkingLevel: LOW} and no budget", tc)
	}
	if req.Config.ThinkingConfig.ThinkingBudget == nil {
		t.Error("the caller's config was changed")
	}
}

// TestLabelsStrippedOnDeveloperAPIKeptOnVertex: ADK v2.9.0 stamps
// Config.Labels["adk_agent_name"] on every model call. Vertex AI accepts
// request labels for per-agent billing, while the Gemini Developer API
// rejects them, so the Developer API backend strips Labels on a copy
// without mutating the caller's config.
func TestLabelsStrippedOnDeveloperAPIKeptOnVertex(t *testing.T) {
	for _, stream := range []bool{false, true} {
		mode := "unary"
		replyFn := func() func(http.ResponseWriter, *http.Request) { return jsonReply(http.StatusOK, answer) }
		if stream {
			mode = "stream"
			replyFn = func() func(http.ResponseWriter, *http.Request) { return sse(answer) }
		}
		t.Run("developer API strips labels/"+mode, func(t *testing.T) {
			s := &server{steps: []func(http.ResponseWriter, *http.Request){replyFn()}}
			c := apiClient(t, s, gemini.Options{})
			req := &llm.Request{
				Contents: []*genai.Content{genai.NewContentFromText("hi", genai.RoleUser)},
				Config:   &genai.GenerateContentConfig{Labels: map[string]string{"adk_agent_name": "core_agent"}},
			}
			if _, err := collect(t, c.Model("gemini-3.6-flash"), context.Background(), req, stream); err != nil {
				t.Fatal(err)
			}
			if got, present := s.bodies[0]["labels"]; present {
				t.Errorf("developer API wire body carried labels = %v, want stripped", got)
			}
			if req.Config.Labels["adk_agent_name"] != "core_agent" {
				t.Errorf("caller's req.Config.Labels mutated: %v", req.Config.Labels)
			}
		})

		t.Run("vertex AI keeps labels/"+mode, func(t *testing.T) {
			s := &server{steps: []func(http.ResponseWriter, *http.Request){replyFn()}}
			c := vertexClient(t, s, gemini.BuiltinTools{})
			req := &llm.Request{
				Contents: []*genai.Content{genai.NewContentFromText("hi", genai.RoleUser)},
				Config:   &genai.GenerateContentConfig{Labels: map[string]string{"adk_agent_name": "core_agent"}},
			}
			if _, err := collect(t, c.Model("gemini-3.6-flash"), context.Background(), req, stream); err != nil {
				t.Fatal(err)
			}
			labels, _ := s.bodies[0]["labels"].(map[string]any)
			if labels["adk_agent_name"] != "core_agent" {
				t.Errorf("vertex AI wire body labels = %v, want adk_agent_name=core_agent", s.bodies[0]["labels"])
			}
		})
	}
}
