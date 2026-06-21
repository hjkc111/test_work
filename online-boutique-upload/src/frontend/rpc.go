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
	"time"

	pb "github.com/GoogleCloudPlatform/microservices-demo/src/frontend/genproto"

	"github.com/pkg/errors"
	"google.golang.org/grpc/metadata"
)

const (
	avoidNoopCurrencyConversionRPC = false
)

func (fe *frontendServer) getCurrencies(ctx context.Context) ([]string, error) {
	currs, err := pb.NewCurrencyServiceClient(fe.currencySvcConn).
		GetSupportedCurrencies(ctx, &pb.Empty{})
	if err != nil {
		return nil, err
	}
	var out []string
	for _, c := range currs.CurrencyCodes {
		if _, ok := whitelistedCurrencies[c]; ok {
			out = append(out, c)
		}
	}
	return out, nil
}

func (fe *frontendServer) getProducts(ctx context.Context, lang string) ([]*pb.Product, error) {
	ctx = metadata.AppendToOutgoingContext(ctx, "lang", lang)
	resp, err := pb.NewProductCatalogServiceClient(fe.productCatalogSvcConn).
		ListProducts(ctx, &pb.Empty{})
	return resp.GetProducts(), err
}

func (fe *frontendServer) getProduct(ctx context.Context, id, lang string) (*pb.Product, error) {
	ctx = metadata.AppendToOutgoingContext(ctx, "lang", lang)
	resp, err := pb.NewProductCatalogServiceClient(fe.productCatalogSvcConn).
		GetProduct(ctx, &pb.GetProductRequest{Id: id})
	return resp, err
}

func (fe *frontendServer) getCart(ctx context.Context, userID string) ([]*pb.CartItem, error) {
	resp, err := pb.NewCartServiceClient(fe.cartSvcConn).GetCart(ctx, &pb.GetCartRequest{UserId: userID})
	return resp.GetItems(), err
}

func (fe *frontendServer) emptyCart(ctx context.Context, userID string) error {
	_, err := pb.NewCartServiceClient(fe.cartSvcConn).EmptyCart(ctx, &pb.EmptyCartRequest{UserId: userID})
	return err
}

func (fe *frontendServer) insertCart(ctx context.Context, userID, productID string, quantity int32) error {
	_, err := pb.NewCartServiceClient(fe.cartSvcConn).AddItem(ctx, &pb.AddItemRequest{
		UserId: userID,
		Item: &pb.CartItem{
			ProductId: productID,
			Quantity:  quantity},
	})
	return err
}

func (fe *frontendServer) convertCurrency(ctx context.Context, money *pb.Money, currency string) (*pb.Money, error) {
	if avoidNoopCurrencyConversionRPC && money.GetCurrencyCode() == currency {
		return money, nil
	}
	return pb.NewCurrencyServiceClient(fe.currencySvcConn).
		Convert(ctx, &pb.CurrencyConversionRequest{
			From:   money,
			ToCode: currency})
}

func (fe *frontendServer) getShippingQuote(ctx context.Context, items []*pb.CartItem, currency string) (*pb.Money, error) {
	quote, err := pb.NewShippingServiceClient(fe.shippingSvcConn).GetQuote(ctx,
		&pb.GetQuoteRequest{
			Address: nil,
			Items:   items})
	if err != nil {
		return nil, err
	}
	localized, err := fe.convertCurrency(ctx, quote.GetCostUsd(), currency)
	return localized, errors.Wrap(err, "failed to convert currency for shipping cost")
}

func (fe *frontendServer) getRecommendations(ctx context.Context, userID string, productIDs []string) ([]*pb.Product, error) {
	resp, err := pb.NewRecommendationServiceClient(fe.recommendationSvcConn).ListRecommendations(ctx,
		&pb.ListRecommendationsRequest{UserId: userID, ProductIds: productIDs})
	if err != nil {
		return nil, err
	}
	out := make([]*pb.Product, len(resp.GetProductIds()))
	for i, v := range resp.GetProductIds() {
		p, err := fe.getProduct(ctx, v, "en")
		if err != nil {
			return nil, errors.Wrapf(err, "failed to get recommended product info (#%s)", v)
		}
		out[i] = p
	}
	if len(out) > 4 {
		out = out[:4] // take only first four to fit the UI
	}
	return out, err
}

func (fe *frontendServer) getAd(ctx context.Context, ctxKeys []string) ([]*pb.Ad, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Millisecond*100)
	defer cancel()

	resp, err := pb.NewAdServiceClient(fe.adSvcConn).GetAds(ctx, &pb.AdRequest{
		ContextKeys: ctxKeys,
	})
	return resp.GetAds(), errors.Wrap(err, "failed to get ads")
}

// --------------- User Service RPCs ---------------

func (fe *frontendServer) registerUser(ctx context.Context, username, email, password string) (*pb.RegisterResponse, error) {
	resp, err := pb.NewUserServiceClient(fe.userSvcConn).Register(ctx, &pb.RegisterRequest{
		Username: username,
		Email:    email,
		Password: password,
	})
	return resp, errors.Wrap(err, "failed to register user")
}

func (fe *frontendServer) loginUser(ctx context.Context, email, password string) (*pb.LoginResponse, error) {
	resp, err := pb.NewUserServiceClient(fe.userSvcConn).Login(ctx, &pb.LoginRequest{
		Email:    email,
		Password: password,
	})
	return resp, errors.Wrap(err, "failed to login")
}

func (fe *frontendServer) getUserProfile(ctx context.Context, userID string) (*pb.UserProfile, error) {
	resp, err := pb.NewUserServiceClient(fe.userSvcConn).GetProfile(ctx, &pb.GetProfileRequest{
		UserId: userID,
	})
	return resp, errors.Wrap(err, "failed to get profile")
}

// --------------- Order History Service RPCs ---------------

func (fe *frontendServer) createOrder(ctx context.Context, userID string, order *pb.OrderResult) (*pb.CreateOrderResponse, error) {
	resp, err := pb.NewOrderHistoryServiceClient(fe.orderHistorySvcConn).CreateOrder(ctx, &pb.CreateOrderRequest{
		UserId: userID,
		Order:  order,
	})
	return resp, errors.Wrap(err, "failed to create order")
}

func (fe *frontendServer) listOrders(ctx context.Context, userID string, page, pageSize int32) (*pb.ListOrdersResponse, error) {
	resp, err := pb.NewOrderHistoryServiceClient(fe.orderHistorySvcConn).ListOrders(ctx, &pb.ListOrdersRequest{
		UserId:   userID,
		Page:     page,
		PageSize: pageSize,
	})
	return resp, errors.Wrap(err, "failed to list orders")
}

func (fe *frontendServer) getOrder(ctx context.Context, orderID string) (*pb.OrderResult, error) {
	resp, err := pb.NewOrderHistoryServiceClient(fe.orderHistorySvcConn).GetOrder(ctx, &pb.GetOrderRequest{
		OrderId: orderID,
	})
	return resp, errors.Wrap(err, "failed to get order")
}

func (fe *frontendServer) cancelOrder(ctx context.Context, orderID, userID string) (*pb.CancelOrderResponse, error) {
	resp, err := pb.NewOrderHistoryServiceClient(fe.orderHistorySvcConn).CancelOrder(ctx, &pb.CancelOrderRequest{
		OrderId: orderID,
		UserId:  userID,
	})
	return resp, errors.Wrap(err, "failed to cancel order")
}

// --------------- Inventory Service RPCs ---------------

func (fe *frontendServer) getStock(ctx context.Context, productID string) (*pb.GetStockResponse, error) {
	resp, err := pb.NewInventoryServiceClient(fe.inventorySvcConn).GetStock(ctx, &pb.GetStockRequest{
		ProductId: productID,
	})
	return resp, errors.Wrap(err, "failed to get stock")
}

func (fe *frontendServer) reserveStock(ctx context.Context, productID string, quantity int32) (*pb.ReserveStockResponse, error) {
	resp, err := pb.NewInventoryServiceClient(fe.inventorySvcConn).ReserveStock(ctx, &pb.ReserveStockRequest{
		ProductId: productID,
		Quantity:  quantity,
	})
	return resp, errors.Wrap(err, "failed to reserve stock")
}

func (fe *frontendServer) sendNotification(ctx context.Context, userID, ntype, title, msg, orderID string) error {
	_, err := pb.NewNotificationServiceClient(fe.notifSvcConn).SendNotification(ctx, &pb.SendNotificationRequest{
		UserId: userID, Type: ntype, Title: title, Message: msg, OrderId: orderID,
	})
	return err
}

func (fe *frontendServer) listNotifications(ctx context.Context, userID string) (*pb.ListNotificationsResponse, error) {
	return pb.NewNotificationServiceClient(fe.notifSvcConn).ListNotifications(ctx, &pb.ListNotificationsRequest{
		UserId: userID, Page: 1, PageSize: 50,
	})
}

// --------------- Review Service RPCs ---------------
func (fe *frontendServer) createReview(ctx context.Context, userID, productID, content string, rating int32) (*pb.Review, error) {
	return pb.NewReviewServiceClient(fe.reviewSvcConn).CreateReview(ctx, &pb.CreateReviewRequest{
		UserId: userID, ProductId: productID, Rating: rating, Content: content,
	})
}

func (fe *frontendServer) listReviews(ctx context.Context, productID string) (*pb.ListReviewsResponse, error) {
	return pb.NewReviewServiceClient(fe.reviewSvcConn).ListReviews(ctx, &pb.ListReviewsRequest{
		ProductId: productID, Page: 1, PageSize: 50,
	})
}

func (fe *frontendServer) getAverageRating(ctx context.Context, productID string) (*pb.RatingResponse, error) {
	return pb.NewReviewServiceClient(fe.reviewSvcConn).GetAverageRating(ctx, &pb.GetRatingRequest{
		ProductId: productID,
	})
}

func (fe *frontendServer) validateCoupon(ctx context.Context, code, userID string, total *pb.Money) (*pb.ValidateCouponResponse, error) {
	return pb.NewCouponServiceClient(fe.couponSvcConn).ValidateCoupon(ctx, &pb.ValidateCouponRequest{
		Code: code, UserId: userID, OrderTotal: total,
	})
}

func (fe *frontendServer) applyCoupon(ctx context.Context, code, userID string) (*pb.ApplyCouponResponse, error) {
	return pb.NewCouponServiceClient(fe.couponSvcConn).ApplyCoupon(ctx, &pb.ApplyCouponRequest{
		Code: code, UserId: userID,
	})
}
