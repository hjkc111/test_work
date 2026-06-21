// Copyright 2018 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

type ctxKeyLog struct{}
type ctxKeyRequestID struct{}

type logHandler struct {
	log  *logrus.Logger
	next http.Handler
}

type responseRecorder struct {
	b      int
	status int
	w      http.ResponseWriter
}

func (r *responseRecorder) Header() http.Header { return r.w.Header() }

func (r *responseRecorder) Write(p []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	n, err := r.w.Write(p)
	r.b += n
	return n, err
}

func (r *responseRecorder) WriteHeader(statusCode int) {
	r.status = statusCode
	r.w.WriteHeader(statusCode)
}

func (lh *logHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	requestID, _ := uuid.NewRandom()
	ctx = context.WithValue(ctx, ctxKeyRequestID{}, requestID.String())

	start := time.Now()
	rr := &responseRecorder{w: w}
	log := lh.log.WithFields(logrus.Fields{
		"http.req.path":   r.URL.Path,
		"http.req.method": r.Method,
		"http.req.id":     requestID.String(),
	})
	if v, ok := r.Context().Value(ctxKeySessionID{}).(string); ok {
		log = log.WithField("session", v)
	}
	log.Debug("request started")
	defer func() {
		log.WithFields(logrus.Fields{
			"http.resp.took_ms": int64(time.Since(start) / time.Millisecond),
			"http.resp.status":  rr.status,
			"http.resp.bytes":   rr.b}).Debugf("request complete")
	}()

	ctx = context.WithValue(ctx, ctxKeyLog{}, log)
	r = r.WithContext(ctx)
	lh.next.ServeHTTP(rr, r)
}

func ensureSessionID(next http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var sessionID string
		c, err := r.Cookie(cookieSessionID)
		if err == http.ErrNoCookie {
			if os.Getenv("ENABLE_SINGLE_SHARED_SESSION") == "true" {
				// Hard coded user id, shared across sessions
				sessionID = "12345678-1234-1234-1234-123456789123"
			} else {
				u, _ := uuid.NewRandom()
				sessionID = u.String()
			}
			http.SetCookie(w, &http.Cookie{
				Name:   cookieSessionID,
				Value:  sessionID,
				MaxAge: cookieMaxAge,
			})
		} else if err != nil {
			return
		} else {
			sessionID = c.Value
		}
		ctx := context.WithValue(r.Context(), ctxKeySessionID{}, sessionID)
		r = r.WithContext(ctx)
		next.ServeHTTP(w, r)
	}
}

// getUserID extracts the logged-in user ID from cookies.
func getUserID(r *http.Request) string {
	c, err := r.Cookie(cookieUserID)
	if err != nil {
		return ""
	}
	return c.Value
}

// getUserToken extracts the auth token from cookies.
func getUserToken(r *http.Request) string {
	c, err := r.Cookie(cookieUserToken)
	if err != nil {
		return ""
	}
	return c.Value
}

// setUserCookie sets the user authentication cookies.
func setUserCookie(w http.ResponseWriter, userID, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:   cookieUserID,
		Value:  userID,
		MaxAge: cookieMaxAge,
		Path:   "/",
	})
	http.SetCookie(w, &http.Cookie{
		Name:   cookieUserToken,
		Value:  token,
		MaxAge: cookieMaxAge,
		Path:   "/",
	})
}

// getEffectiveUserID returns the logged-in user ID if available, otherwise the session ID.
func getEffectiveUserID(r *http.Request) string {
	userID := getUserID(r)
	if userID != "" {
		return userID
	}
	return sessionID(r)
}

// clearUserCookie clears the user authentication cookies.
func clearUserCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:   cookieUserID,
		Value:  "",
		MaxAge: -1,
		Path:   "/",
	})
	http.SetCookie(w, &http.Cookie{
		Name:   cookieUserToken,
		Value:  "",
		MaxAge: -1,
		Path:   "/",
	})
}

func setCouponCookie(w http.ResponseWriter, code, ctype string, value float64) {
	v := fmt.Sprintf("%s|%s|%f", code, ctype, value)
	http.SetCookie(w, &http.Cookie{Name: cookiePrefix + "coupon", Value: v, MaxAge: 3600, Path: "/"})
}

func getCouponCookie(r *http.Request) (code, ctype string, value float64) {
	c, err := r.Cookie(cookiePrefix + "coupon")
	if err != nil { return "", "", 0 }
	parts := strings.SplitN(c.Value, "|", 3)
	if len(parts) < 3 { return "", "", 0 }
	v, _ := strconv.ParseFloat(parts[2], 64)
	return parts[0], parts[1], v
}

func clearCouponCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: cookiePrefix + "coupon", Value: "", MaxAge: -1, Path: "/"})
}

func getCouponCode(r *http.Request) string {
	c, err := r.Cookie(cookiePrefix + "coupon")
	if err != nil { return "" }
	parts := strings.SplitN(c.Value, "|", 2)
	if len(parts) < 1 { return "" }
	return parts[0]
}
