-- 18_01_mxv_commodity_catalog
--
-- Nạp danh mục 44 hàng hóa đang niêm yết tại MXV làm dữ liệu tham chiếu mặc định,
-- đồng thời dọn dữ liệu mẫu cũ (`ZLEK25` + chuỗi quote/lệnh/khớp/vị thế giả).
--
-- Nguồn: https://mxv.com.vn/giao-dich/ky-quy.html (QĐ 756/QĐ-TGĐ-MXV 22/09/2026
-- và QĐ 750 17/09/2026) + 44 trang chi tiết /hang-hoa/{nhóm}/{slug}.html.
--
-- Quy ước:
--   * `ZLE` là mã thật của MXV (Dầu đậu tương CBOT) nên UPDATE tại chỗ, không
--     DELETE - hai dòng `customer_commodity_registrations` đang FK tới nó.
--   * 43 mã còn lại INSERT ON CONFLICT DO NOTHING: môi trường nào đã có dòng do
--     người dùng sửa thì giữ nguyên.
--   * `price_limit_type`/`price_limit_value` để NULL khi MXV không công bố con số
--     (handler bỏ qua kiểm tra khi type rỗng); chỉ điền số khi nguồn ghi rõ %.

-- ---------------------------------------------------------------------------
-- 1. Dọn chuỗi dữ liệu mẫu (đúng thứ tự FK)
-- ---------------------------------------------------------------------------

DELETE FROM order_matches
 WHERE order_id IN (SELECT order_id FROM broker_orders WHERE order_id LIKE 'DEV-ORD-%');

DELETE FROM broker_orders WHERE order_id LIKE 'DEV-ORD-%';

-- Chỉ đụng tới ZLEK25 khi nó đúng là hợp đồng mẫu. Môi trường đã có ZLEK25 thật
-- (người dùng tạo qua UI) thì giữ nguyên cả hợp đồng lẫn vị thế của nó.
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM contracts
         WHERE contract_code = 'ZLEK25'
           AND contract_name LIKE '%dev load-test%'
    ) THEN
        DELETE FROM positions       WHERE contract_code = 'ZLEK25';
        DELETE FROM contract_quotes WHERE contract_code = 'ZLEK25';
        DELETE FROM contracts       WHERE contract_code = 'ZLEK25';

        -- `margin_ratio_basket_items.contract_code` không có FK nên không tự dọn.
        UPDATE margin_ratio_basket_items
           SET id = '0001-ZLEK26', contract_code = 'ZLEK26'
         WHERE contract_code = 'ZLEK25'
           AND NOT EXISTS (
               SELECT 1 FROM margin_ratio_basket_items WHERE id = '0001-ZLEK26'
           );
    END IF;
END
$$;

-- ---------------------------------------------------------------------------
-- 2. ZLE: dữ liệu mẫu -> Dầu đậu tương CBOT
-- ---------------------------------------------------------------------------

UPDATE commodities
   SET commodity_name          = 'Dầu đậu tương',
       commodity_group        = 'AGRICULTURE',
       exchange               = 'CBOT',
       exchange_code          = 'CBOT',
       country_code           = 'US',
       contract_size          = '60000',
       contract_unit          = 'pound',
       price_quotation_unit   = 'cent / pound',
       price_quote_desc       = 'cent / pound',
       min_tick_step          = 0.01,
       min_price_step         = 0.01,
       price_quote_unit       = 1.0000,
       price_limit_type       = NULL,
       price_limit_value      = NULL,
       expiration_months      = '1,3,5,7,8,9,10,12',
       trading_hours          = '07:00-19:45;20:30-01:20',
       margin_vnd             = 59690400,
       margin_original_currency = 59690400,
       initial_margin_orig    = 59690400,
       currency               = 'USD',
       currency_code          = 'USD',
       lot                    = 1,
       min_qty                = 1,
       status                 = 'ACTIVE',
       commodity_fee          = 0,
       notes                  = 'Dầu đậu tương CBOT. Độ lớn 60.000 pound/lot, bước giá 0.01 cent/pound.',
       version_id             = version_id + 1
 WHERE commodity_code = 'ZLE'
   -- Chạy lại phải là no-op: chỉ bump `version_id` khi dòng còn là dữ liệu mẫu
   -- (tên cũ "Dau dau tuong ky han"). Nếu không, mỗi lần apply lại sẽ làm lệch
   -- optimistic-lock của người dùng đang giữ `version_id` cũ.
   AND commodity_name IS DISTINCT FROM 'Dầu đậu tương';

-- ---------------------------------------------------------------------------
-- 3. 43 mã còn lại
-- ---------------------------------------------------------------------------

INSERT INTO commodities (
    commodity_code, commodity_name, commodity_group,
    exchange, exchange_code, country_code,
    contract_size, contract_unit, price_quotation_unit, price_quote_desc,
    min_tick_step, min_price_step, price_quote_unit,
    price_limit_type, price_limit_value,
    expiration_months, trading_hours,
    margin_vnd, margin_original_currency, initial_margin_orig,
    currency, currency_code, lot, min_qty, status, commodity_fee, notes, version_id
) VALUES
-- Nông sản (AGRICULTURE) ---------------------------------------------------
('MZC',  'Ngô micro',                 'AGRICULTURE',    'CBOT',   'CBOT',   'US', '500',   'giạ',         'cent / giạ',          'cent / giạ',          0.5,    0.5,    1.0000, NULL, NULL, '3,5,7,9,12',            '07:00-19:45;20:30-01:20', 3230000,   3230000,   3230000,   'USD', 'USD', 1, 1, 'ACTIVE', 0, 'Ngô CBOT mini.', 1),
('MZS',  'Đậu tương micro',           'AGRICULTURE',    'CBOT',   'CBOT',   'US', '500',   'giạ',         'cent / giạ',          'cent / giạ',          0.5,    0.5,    1.0000, NULL, NULL, '1,3,5,7,8,9,11',        '07:00-19:45;20:30-01:20', 7932880,   7932880,   7932880,   'USD', 'USD', 1, 1, 'ACTIVE', 0, 'Đậu tương CBOT micro.', 1),
('MZL',  'Dầu đậu tương micro',       'AGRICULTURE',    'CBOT',   'CBOT',   'US', '6000',  'pound',       'cent / pound',        'cent / pound',        0.02,   0.02,   1.0000, NULL, NULL, '1,3,5,7,8,9,10,12',     '07:00-19:45;20:30-01:20', 5969040,   5969040,   5969040,   'USD', 'USD', 1, 1, 'ACTIVE', 0, 'Dầu đậu tương CBOT micro.', 1),
('MZM',  'Khô đậu tương micro',       'AGRICULTURE',    'CBOT',   'CBOT',   'US', '10',    'tấn thiếu',   'USD / tấn thiếu',     'USD / tấn thiếu',     0.2,    0.2,    1.0000, NULL, NULL, '1,3,5,7,8,9,10,12',     '07:00-19:45;20:30-01:20', 4418640,   4418640,   4418640,   'USD', 'USD', 1, 1, 'ACTIVE', 0, 'Khô đậu tương CBOT micro.', 1),
('MZW',  'Lúa mì micro',              'AGRICULTURE',    'CBOT',   'CBOT',   'US', '500',   'giạ',         'cent / giạ',          'cent / giạ',          0.5,    0.5,    1.0000, NULL, NULL, '3,5,7,9,12',            '07:00-19:45;20:30-01:20', 5839840,   5839840,   5839840,   'USD', 'USD', 1, 1, 'ACTIVE', 0, 'Lúa mì CBOT micro.', 1),
('ZCE',  'Ngô',                       'AGRICULTURE',    'CBOT',   'CBOT',   'US', '5000',  'giạ',         'cent / giạ',          'cent / giạ',          0.25,   0.25,   1.0000, NULL, NULL, '3,5,7,9,12',            '07:00-19:45;20:30-01:20', 32325840,  32325840,  32325840,  'USD', 'USD', 1, 1, 'ACTIVE', 0, 'Ngô CBOT.', 1),
('ZSE',  'Đậu tương',                 'AGRICULTURE',    'CBOT',   'CBOT',   'US', '5000',  'giạ',         'cent / giạ',          'cent / giạ',          0.25,   0.25,   1.0000, NULL, NULL, '1,3,5,7,8,9,11',        '07:00-19:45;20:30-01:20', 73127200,  73127200,  73127200,  'USD', 'USD', 1, 1, 'ACTIVE', 0, 'Đậu tương CBOT.', 1),
('ZME',  'Khô đậu tương',             'AGRICULTURE',    'CBOT',   'CBOT',   'US', '100',   'tấn thiếu',   'USD / tấn thiếu',     'USD / tấn thiếu',     0.1,    0.1,    1.0000, NULL, NULL, '1,3,5,7,8,9,10,12',     '07:00-19:45;20:30-01:20', 44057200,  44057200,  44057200,  'USD', 'USD', 1, 1, 'ACTIVE', 0, 'Khô đậu tương CBOT, 100 tấn thiếu (~91 tấn).', 1),
('ZWA',  'Lúa mì Chicago SRW',        'AGRICULTURE',    'CBOT',   'CBOT',   'US', '5000',  'giạ',         'cent / giạ',          'cent / giạ',          0.25,   0.25,   1.0000, NULL, NULL, '3,5,7,9,12',            '07:00-19:45;20:30-01:20', 58269200,  58269200,  58269200,  'USD', 'USD', 1, 1, 'ACTIVE', 0, 'Lúa mì Chicago Soft Red Winter CBOT.', 1),
('XC',   'Ngô mini',                  'AGRICULTURE',    'CBOT',   'CBOT',   'US', '1000',  'giạ',         'cent / giạ',          'cent / giạ',          0.125,  0.125,  1.0000, NULL, NULL, '3,5,7,9,12',            '07:00-19:45;20:30-01:20', 6460000,   6460000,   6460000,   'USD', 'USD', 1, 1, 'ACTIVE', 0, 'Ngô CBOT mini.', 1),
('XB',   'Đậu tương mini',            'AGRICULTURE',    'CBOT',   'CBOT',   'US', '1000',  'giạ',         'cent / giạ',          'cent / giạ',          0.125,  0.125,  1.0000, NULL, NULL, '1,3,5,7,8,9,11',        '07:00-19:45;20:30-01:20', 14625440,  14625440,  14625440,  'USD', 'USD', 1, 1, 'ACTIVE', 0, 'Đậu tương CBOT mini.', 1),
('XW',   'Lúa mì mini',               'AGRICULTURE',    'CBOT',   'CBOT',   'US', '1000',  'giạ',         'cent / giạ',          'cent / giạ',          0.125,  0.125,  1.0000, NULL, NULL, '3,5,7,9,12',            '07:00-19:45;20:30-01:20', 11653840,  11653840,  11653840,  'USD', 'USD', 1, 1, 'ACTIVE', 0, 'Lúa mì Chicago SRW mini.', 1),
('KWE',  'Lúa mì Kansas',             'AGRICULTURE',    'CBOT',   'CBOT',   'US', '5000',  'giạ',         'cent / giạ',          'cent / giạ',          0.25,   0.25,   1.0000, NULL, NULL, '3,5,7,9,12',            '07:00-19:45;20:30-01:20', 56848000,  56848000,  56848000,  'USD', 'USD', 1, 1, 'ACTIVE', 0, 'Lúa mì Kansas CBOT.', 1),

-- Nguyên liệu công nghiệp (INDUSTRIAL_RAW) ---------------------------------
('KCE',  'Cà phê Arabica ICE US',     'INDUSTRIAL_RAW', 'ICEUS',  'ICEUS',  'US', '37500', 'pound',       'cent / pound',        'cent / pound',        0.05,   0.05,   1.0000, NULL, NULL, '3,5,7,9,12',            '15:15-00:30',             430313520, 430313520, 430313520, 'USD', 'USD', 1, 1, 'ACTIVE', 0, 'Cà phê Arabica ICE US.', 1),
('SBE',  'Đường 11 ICE US',           'INDUSTRIAL_RAW', 'ICEUS',  'ICEUS',  'US', '112000','pound',       'cent / pound',        'cent / pound',        0.01,   0.01,   1.0000, NULL, NULL, '3,5,7,10',              '14:30-00:00',             34703120,  34703120,  34703120,  'USD', 'USD', 1, 1, 'ACTIVE', 0, 'Đường thô số 11 ICE US.', 1),
('LRC',  'Cà phê Robusta ICE',        'INDUSTRIAL_RAW', 'ICEEU',  'ICEEU',  'GB', '10',    'tấn',         'USD / tấn',           'USD / tấn',           1,      1,      1.0000, NULL, NULL, '1,3,5,7,9,11',          '15:00-23:30',             97210080,  97210080,  97210080,  'USD', 'USD', 1, 1, 'ACTIVE', 0, 'Cà phê Robusta ICE EU.', 1),
('TRU',  'Cao su RSS3 OSE',           'INDUSTRIAL_RAW', 'OSE',    'OSE',    'JP', '5',     'tấn',         'JPY / kg',            'JPY / kg',            0.1,    0.1,    1.0000, 'RELATIVE', 10.0, '1,2,3,4,5,6,7,8,9,10,11,12', '07:00-13:45;15:00-17:00', 21202500, 21202500, 21202500, 'JPY', 'JPY', 1, 1, 'ACTIVE', 0, 'Cao su RSS3 OSE, biên độ 10% giá thanh toán.', 1),
('CTE',  'Bông loại 2 ICE US',        'INDUSTRIAL_RAW', 'ICEUS',  'ICEUS',  'US', '50000', 'pound',       'cent / pound',        'cent / pound',        0.01,   0.01,   1.0000, NULL, NULL, '3,5,7,10,12',           '08:00-01:20',             57571520,  57571520,  57571520,  'USD', 'USD', 1, 1, 'ACTIVE', 0, 'Bông loại 2 ICE US, biên độ 3-7 cent/pound.', 1),
('CCE',  'Ca cao ICE US',             'INDUSTRIAL_RAW', 'ICEUS',  'ICEUS',  'US', '10',    'tấn',         'USD / tấn',           'USD / tấn',           1,      1,      1.0000, NULL, NULL, '3,5,7,9,12',            '15:45-00:30',             183334800, 183334800, 183334800, 'USD', 'USD', 1, 1, 'ACTIVE', 0, 'Ca cao ICE US.', 1),
('ZFT',  'Cao su TSR20 SICOM',        'INDUSTRIAL_RAW', 'SGX',    'SGX',    'SG', '5',     'tấn',         'cent / kg',           'cent / kg',           0.1,    0.1,    1.0000, 'RELATIVE', 10.0, '1,2,3,4,5,6,7,8,9,10,11,12', '06:55-17:00;17:15-22:00', 25581600, 25581600, 25581600, 'USD', 'USD', 1, 1, 'ACTIVE', 0, 'Cao su TSR20 SICOM, biên độ 10% giá thanh toán.', 1),
('MPO',  'Dầu cọ thô BMDX',           'INDUSTRIAL_RAW', 'BMDX',   'BMDX',   'MY', '25',    'tấn',         'MYR / tấn',           'MYR / tấn',           1,      1,      1.0000, NULL, NULL, '1,2,3,4,5,6,7,8,9,10,11,12', '09:30-11:30;13:30-17:00;20:00-22:30', 49992000, 49992000, 49992000, 'MYR', 'MYR', 1, 1, 'ACTIVE', 0, 'Dầu cọ thô BMDX, tháng hiện tại + 11 tháng + tháng lẻ 3 năm.', 1),
('QW',   'Đường trắng ICE EU',        'INDUSTRIAL_RAW', 'ICEEU',  'ICEEU',  'GB', '50',    'tấn',         'USD / tấn',           'USD / tấn',           0.1,    0.1,    1.0000, NULL, NULL, '3,5,8,10,12',           '14:45-00:00',             53075360,  53075360,  53075360,  'USD', 'USD', 1, 1, 'ACTIVE', 0, 'Đường trắng ICE EU.', 1),

-- Kim loại (METALS) --------------------------------------------------------
('SI5CO', 'Bạc Nano 5',               'METALS',         'ACM',    'ACM',    'US', '100',   'troy ounce',  'USD / troy ounce',    'USD / troy ounce',    0.005,  0.005,  1.0000, NULL, NULL, '1,3,5,7,9,12',          '05:00-04:00',             7752000,   7752000,   7752000,   'USD', 'USD', 1, 1, 'ACTIVE', 0, 'Bạc Nano 5 ACM.', 1),
('PL1NY', 'Bạch kim Nano 1',          'METALS',         'ACM',    'ACM',    'US', '5',     'troy ounce',  'USD / troy ounce',    'USD / troy ounce',    0.1,    0.1,    1.0000, NULL, NULL, '1,4,7,10',              '05:00-04:00',             13488480,  13488480,  13488480,  'USD', 'USD', 1, 1, 'ACTIVE', 0, 'Bạch kim Nano 1 ACM.', 1),
('CP2CO', 'Đồng Nano 2',              'METALS',         'ACM',    'ACM',    'US', '1000',  'pound',       'USD / pound',         'USD / pound',         0.0005, 0.0005, 1.0000, NULL, NULL, '3,5,7,9,12',            '05:00-04:00',             7932880,   7932880,   7932880,   'USD', 'USD', 1, 1, 'ACTIVE', 0, 'Đồng Nano 2 ACM.', 1),
('MQI',  'Bạc mini COMEX',            'METALS',         'COMEX',  'COMEX',  'US', '2500',  'troy ounce',  'USD / troy ounce',    'USD / troy ounce',    0.0125, 0.0125, 1.0000, NULL, NULL, '1,3,5,7,9,12',          '05:00-04:00',             297754320, 297754320, 297754320, 'USD', 'USD', 1, 1, 'ACTIVE', 0, 'Bạc mini COMEX.', 1),
('MQC',  'Đồng mini COMEX',           'METALS',         'COMEX',  'COMEX',  'US', '12500', 'pound',       'USD / pound',         'USD / pound',         0.002,  0.002,  1.0000, NULL, NULL, '3,5,7,9,12',            '05:00-04:00',             142120000, 142120000, 142120000, 'USD', 'USD', 1, 1, 'ACTIVE', 0, 'Đồng mini COMEX.', 1),
('SIL',  'Bạc micro COMEX',           'METALS',         'COMEX',  'COMEX',  'US', '1000',  'troy ounce',  'USD / troy ounce',    'USD / troy ounce',    0.005,  0.005,  1.0000, NULL, NULL, '1,3,5,7,9,12',          '05:00-04:00',             118683120, 118683120, 118683120, 'USD', 'USD', 1, 1, 'ACTIVE', 0, 'Bạc micro COMEX.', 1),
('MHG',  'Đồng micro COMEX',          'METALS',         'COMEX',  'COMEX',  'US', '2500',  'pound',       'USD / pound',         'USD / pound',         0.0005, 0.0005, 1.0000, NULL, NULL, '3,5,7,9,12',            '05:00-04:00',             28424000,  28424000,  28424000,  'USD', 'USD', 1, 1, 'ACTIVE', 0, 'Đồng micro COMEX.', 1),
('ALI',  'Nhôm COMEX',                'METALS',         'COMEX',  'COMEX',  'US', '25',    'tấn',         'USD / tấn',           'USD / tấn',           0.25,   0.25,   1.0000, NULL, NULL, '1,3,5,7,9,12',          '05:00-04:00',             142120000, 142120000, 142120000, 'USD', 'USD', 1, 1, 'ACTIVE', 0, 'Nhôm COMEX.', 1),
('CPE',  'Đồng COMEX',                'METALS',         'COMEX',  'COMEX',  'US', '25000', 'pound',       'USD / pound',         'USD / pound',         0.0005, 0.0005, 1.0000, NULL, NULL, '3,5,7,9,12',            '05:00-04:00',             284240000, 284240000, 284240000, 'USD', 'USD', 1, 1, 'ACTIVE', 0, 'Đồng COMEX.', 1),
('SIE',  'Bạc COMEX',                 'METALS',         'COMEX',  'COMEX',  'US', '5000',  'troy ounce',  'USD / troy ounce',    'USD / troy ounce',    0.005,  0.005,  1.0000, NULL, NULL, '1,3,5,7,9,12',          '05:00-04:00',             593389760, 593389760, 593389760, 'USD', 'USD', 1, 1, 'ACTIVE', 0, 'Bạc COMEX.', 1),
('PLE',  'Bạch kim NYMEX',            'METALS',         'NYMEX',  'NYMEX',  'US', '50',    'troy ounce',  'USD / troy ounce',    'USD / troy ounce',    0.1,    0.1,    1.0000, NULL, NULL, '1,4,7,10',              '05:00-04:00',             174704240, 174704240, 174704240, 'USD', 'USD', 1, 1, 'ACTIVE', 0, 'Bạch kim NYMEX.', 1),
('SSC',  'Thép phế liệu CFR Thổ Nhĩ Kỳ LME', 'METALS', 'LME',    'LME',    'GB', '10',    'tấn',         'USD / tấn',           'USD / tấn',           0.5,    0.5,    1.0000, NULL, NULL, '1,2,3,4,5,6,7,8,9,10,11,12', '07:00-01:00',         6718400,   6718400,   6718400,   'USD', 'USD', 1, 1, 'ACTIVE', 0, 'Thép phế liệu CFR Thổ Nhĩ Kỳ LME.', 1),
('SSR',  'Thép thanh vằn FOB Thổ Nhĩ Kỳ LME', 'METALS', 'LME',    'LME',    'GB', '10',    'tấn',         'USD / tấn',           'USD / tấn',           0.5,    0.5,    1.0000, NULL, NULL, '1,2,3,4,5,6,7,8,9,10,11,12', '07:00-01:00',         9819200,   9819200,   9819200,   'USD', 'USD', 1, 1, 'ACTIVE', 0, 'Thép thanh vằn FOB Thổ Nhĩ Kỳ LME.', 1),
('LHC',  'Thép cuộn cán nóng FOB Trung Quốc LME', 'METALS', 'LME', 'LME',   'GB', '10',    'tấn',         'USD / tấn',           'USD / tấn',           0.5,    0.5,    1.0000, NULL, NULL, '1,2,3,4,5,6,7,8,9,10,11,12', '07:00-01:00',         5943200,   5943200,   5943200,   'USD', 'USD', 1, 1, 'ACTIVE', 0, 'Thép cuộn cán nóng FOB Trung Quốc LME.', 1),
('LEDZ', 'Chì LME',                   'METALS',         'LME',    'LME',    'GB', '25',    'tấn',         'USD / tấn',           'USD / tấn',           0.5,    0.5,    1.0000, 'RELATIVE', 15.0, '1,2,3,4,5,6,7,8,9,10,11,12', '07:00-01:00',         76228000,  76228000,  76228000,  'USD', 'USD', 1, 1, 'ACTIVE', 0, 'Chì LME, biên độ 15% giá đóng cửa.', 1),
('LDKZ', 'Đồng LME',                  'METALS',         'LME',    'LME',    'GB', '25',    'tấn',         'USD / tấn',           'USD / tấn',           0.5,    0.5,    1.0000, 'RELATIVE', 12.0, '1,2,3,4,5,6,7,8,9,10,11,12', '07:00-01:00',         619514000, 619514000, 619514000, 'USD', 'USD', 1, 1, 'ACTIVE', 0, 'Đồng LME, biên độ 12% giá đóng cửa.', 1),
('LZHZ', 'Kẽm LME',                   'METALS',         'LME',    'LME',    'GB', '25',    'tấn',         'USD / tấn',           'USD / tấn',           0.5,    0.5,    1.0000, 'RELATIVE', 15.0, '1,2,3,4,5,6,7,8,9,10,11,12', '07:00-01:00',         197676000, 197676000, 197676000, 'USD', 'USD', 1, 1, 'ACTIVE', 0, 'Kẽm LME, biên độ 15% giá đóng cửa.', 1),
('LALZ', 'Nhôm LME',                  'METALS',         'LME',    'LME',    'GB', '25',    'tấn',         'USD / tấn',           'USD / tấn',           0.5,    0.5,    1.0000, 'RELATIVE', 12.0, '1,2,3,4,5,6,7,8,9,10,11,12', '07:00-01:00',         124032000, 124032000, 124032000, 'USD', 'USD', 1, 1, 'ACTIVE', 0, 'Nhôm LME, biên độ 12% giá đóng cửa.', 1),
('LNIZ', 'Niken LME',                 'METALS',         'LME',    'LME',    'GB', '6',     'tấn',         'USD / tấn',           'USD / tấn',           5,      5,      1.0000, 'RELATIVE', 15.0, '1,2,3,4,5,6,7,8,9,10,11,12', '07:00-01:00',         250854720, 250854720, 250854720, 'USD', 'USD', 1, 1, 'ACTIVE', 0, 'Niken LME, biên độ 15% giá đóng cửa.', 1),
('LTIZ', 'Thiếc LME',                 'METALS',         'LME',    'LME',    'GB', '5',     'tấn',         'USD / tấn',           'USD / tấn',           5,      5,      1.0000, 'RELATIVE', 15.0, '1,2,3,4,5,6,7,8,9,10,11,12', '07:00-01:00',         867707200, 867707200, 867707200, 'USD', 'USD', 1, 1, 'ACTIVE', 0, 'Thiếc LME, biên độ 15% giá đóng cửa.', 1),
('FEF',  'Quặng sắt IODEX SGX',       'METALS',         'SGX',    'SGX',    'SG', '100',   'tấn',         'USD / tấn',           'USD / tấn',           0.05,   0.05,   1.0000, NULL, NULL, '1,2,3,4,5,6,7,8,9,10,11,12', '06:25-19:00;19:15-04:15', 22739200, 22739200, 22739200, 'USD', 'USD', 1, 1, 'ACTIVE', 0, 'Quặng sắt IODEX SGX.', 1)
ON CONFLICT (commodity_code) DO NOTHING;

-- ---------------------------------------------------------------------------
-- 4. `id` cho các dòng vừa nạp
-- ---------------------------------------------------------------------------
-- `commodities.id` là NULLable nhưng có UNIQUE index, còn `scanCfgCommodity`
-- quét nó vào `string` (không phải `*string`) — một dòng `id IS NULL` làm
-- `ListCommodities`/`GetCommodity` trả `cannot scan NULL into *string` và hỏng
-- cả màn hình. `SaveCommodity` luôn đặt `id = commodity_code` khi trống, nên
-- quy ước của bảng là `id = commodity_code`. Backfill ở đây để cả DB đã apply
-- bản migration trước đó cũng tự sửa.

UPDATE commodities SET id = commodity_code WHERE id IS NULL;

-- ---------------------------------------------------------------------------
-- 5. Ký quỹ: tách "nguyên tệ" khỏi "VND"
-- ---------------------------------------------------------------------------
-- MXV công bố ký quỹ **bằng VND**, nên ở bước 3 cả 3 cột `margin_vnd` /
-- `margin_original_currency` / `initial_margin_orig` đều nhận số VND. Sai về
-- nghiệp vụ: `margin_original_currency` phải là số tiền **theo nguyên tệ của
-- hợp đồng**, vì server luôn tính lại
-- `margin_vnd = margin_original_currency × tỷ giá(currency_code)`
-- (`CalculateVNDMargin`, gọi ở `product_config_service.go` cho cả GD 9999 và
-- 9998 và khi duyệt tỷ giá). Để nguyên tệ = số VND thì mỗi lần mở form Sửa và
-- lưu, ký quỹ VND bị nhân thêm một lần tỷ giá nữa (TRU: 21.202.500 →
-- 261.744.862.500), tức dữ liệu tự hỏng dần chỉ vì bấm Lưu.
--
-- Cách sửa: chia ngược theo tỷ giá đang có trong `currency_exchange_rates`,
-- rồi tính lại `margin_vnd` từ kết quả đã làm tròn. Nhờ vậy bất biến
-- `margin_vnd = margin_original_currency × tỷ giá` đúng **ngay sau seed**, nên
-- lần lưu đầu tiên không làm đổi con số người dùng nhìn thấy.
--
-- Với USD (42/44 dòng) phép chia là chẵn tuyệt đối ở 4 chữ số thập phân nên
-- `margin_vnd` giữ **nguyên** số MXV công bố. Với JPY/MYR số lẻ vô hạn nên
-- `margin_vnd` lệch dưới 0,01 VND - chấp nhận được, và đổi lại là bất biến
-- đúng thay vì sai.
--
-- Chỉ chạm vào hàng còn mang dấu vết seed (`margin_vnd = margin_original_currency`).
-- Hàng người dùng đã sửa có 2 cột khác nhau nên được bỏ qua, và lần chạy lại
-- là no-op đúng như các bước trên.

UPDATE commodities c
   SET margin_original_currency = ROUND(c.margin_vnd / r.exchange_rate, 4),
       initial_margin_orig      = ROUND(c.margin_vnd / r.exchange_rate, 4),
       margin_vnd               = ROUND(ROUND(c.margin_vnd / r.exchange_rate, 4) * r.exchange_rate, 4)
  FROM currency_exchange_rates r
 WHERE r.currency_code = c.currency_code
   AND r.exchange_rate > 0
   AND c.currency_code <> 'VND'
   AND c.margin_vnd = c.margin_original_currency;
