-- 18_01_mxv_commodity_catalog (down)
--
-- Gỡ 43 hàng hóa đã nạp và trả `ZLE` về dạng dữ liệu mẫu cũ.
-- Không khôi phục `ZLEK25`/`DEV-ORD-*`/`DEV-MTCH-*`: dev seed tự tạo lại hợp đồng
-- mẫu (`ZLEK26`) sau mỗi lần backend khởi động.

UPDATE margin_ratio_basket_items
   SET id = '0001-ZLEK25', contract_code = 'ZLEK25'
 WHERE contract_code = 'ZLEK26'
   AND NOT EXISTS (
       SELECT 1 FROM margin_ratio_basket_items WHERE id = '0001-ZLEK25'
   );

UPDATE commodities
   SET commodity_name             = 'Dau dau tuong ky han',
       commodity_group            = 'AGRICULTURE',
       exchange                   = '',
       exchange_code              = 'UNKNOWN',
       contract_size              = '',
       contract_unit              = '',
       price_quotation_unit       = '',
       price_quote_desc           = NULL,
       min_tick_step              = 0.00001,
       min_price_step             = 0.00001,
       price_limit_type           = 'ABSOLUTE',
       price_limit_value          = NULL,
       expiration_months          = NULL,
       trading_hours              = NULL,
       margin_vnd                 = 300000,
       margin_original_currency   = 12,
       initial_margin_orig        = 12,
       currency                   = 'USD',
       currency_code              = 'USD',
       status                     = 'ACTIVE',
       notes                      = NULL,
       version_id                 = version_id + 1
 WHERE commodity_code = 'ZLE';

DELETE FROM commodities
 WHERE commodity_code IN (
    'MZC',  'MZS',  'MZL',  'MZM',  'MZW',
    'ZCE',  'ZSE',  'ZME',  'ZWA',  'XC',
    'XB',   'XW',   'KWE',
    'KCE',  'SBE',  'LRC',  'TRU',  'CTE',
    'CCE',  'ZFT',  'MPO',  'QW',
    'SI5CO','PL1NY','CP2CO','MQI',  'MQC',
    'SIL',  'MHG',  'ALI',  'CPE',  'SIE',
    'PLE',  'SSC',  'SSR',  'LHC',  'LEDZ',
    'LDKZ', 'LZHZ', 'LALZ', 'LNIZ', 'LTIZ',
    'FEF'
 );
