package pricefeed

import (
	"context"
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInMemoryPriceFeed(t *testing.T) {
	feed := NewInMemoryPriceFeed()
	ctx := context.Background()

	// Chưa có giá → ErrPriceNotFound
	_, err := feed.LastPrice(ctx, "ZLEK25")
	assert.ErrorIs(t, err, ErrPriceNotFound)

	// Set lần đầu + TickCount
	require.NoError(t, feed.SetPrice(ctx, "ZLEK25", decimal.RequireFromString("45.0000")))
	assert.Equal(t, int64(1), feed.TickCount())
	ltp, err := feed.LastPrice(ctx, "ZLEK25")
	require.NoError(t, err)
	assert.True(t, ltp.Equal(decimal.RequireFromString("45.0000")))

	// Cập nhật giá mới
	require.NoError(t, feed.SetPrice(ctx, "ZLEK25", decimal.RequireFromString("47.0000")))
	ltp, err = feed.LastPrice(ctx, "ZLEK25")
	require.NoError(t, err)
	assert.True(t, ltp.Equal(decimal.RequireFromString("47.0000")))
	assert.Equal(t, int64(2), feed.TickCount())

	// Validate đầu vào
	require.Error(t, feed.SetPrice(ctx, "", decimal.NewFromInt(1)))
	require.Error(t, feed.SetPrice(ctx, "ZLEK25", decimal.Zero))
}
