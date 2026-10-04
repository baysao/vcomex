'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { CustomerType, ResidentStatus, IDType, KYCDocument, CustomerBankAccount, AuthorizedPerson } from '@/types/customer';
import { createCustomer, UsersApiError, type CreateCustomerInput } from '@/lib/customersApi';
import { getStoredSession } from '@/lib/authApi';

const toApiDate = (value: string): string | undefined => {
  const date = value.trim();
  if (!date) return undefined;
  return date.includes('T') ? date : `${date}T00:00:00Z`;
};

export default function CreateCustomerPage() {
  const router = useRouter();
  const [activeTab, setActiveTab] = useState<'GENERAL' | 'KYC' | 'BANK' | 'SUBACCT' | 'AUTH' | 'SERVICES'>('GENERAL');
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [successMessage, setSuccessMessage] = useState('');
  const [errorMessage, setErrorMessage] = useState('');

  // 1. General Info State
  const [customerType, setCustomerType] = useState<CustomerType>('INDIVIDUAL');
  const [customerCode, setCustomerCode] = useState('');
  const [custodyAccount, setCustodyAccount] = useState('');
  const [fullName, setFullName] = useState('');
  const [gender, setGender] = useState('OTHER');
  const [dob, setDob] = useState('1995-01-01');
  const [residentStatus, setResidentStatus] = useState<ResidentStatus>('DOMESTIC');
  const [idType, setIdType] = useState<IDType>('CCCD');
  const [idNumber, setIdNumber] = useState('');
  const [idIssueDate, setIdIssueDate] = useState('2021-01-01');
  const [idIssuePlace, setIdIssuePlace] = useState('Cục CSQLHC về TTXH');
  const [taxCode, setTaxCode] = useState('');
  const [withholdTax, setWithholdTax] = useState(false);
  const [intlName, setIntlName] = useState('');
  const [nationality, setNationality] = useState('Việt Nam');
  const [email, setEmail] = useState('');
  const [phoneNumber, setPhoneNumber] = useState('');
  const [phoneNumber2, setPhoneNumber2] = useState('');
  const [address, setAddress] = useState('');
  const [mailingAddress, setMailingAddress] = useState('');
  const [callPin, setCallPin] = useState('');
  const [married, setMarried] = useState(false);
  const [country, setCountry] = useState('234');
  const [province, setProvince] = useState('');
  const [manageGroup, setManageGroup] = useState('');
  const [description, setDescription] = useState('');

  // 2. KYC Documents State
  const [documents, setDocuments] = useState<KYCDocument[]>([
    { doc_type: 'CCCD_FRONT', doc_number: '', issue_place: 'Cục CSQLHC về TTXH', front_image_url: 'https://example.com/cccd-front.jpg' },
    { doc_type: 'CCCD_BACK', doc_number: '', issue_place: 'Cục CSQLHC về TTXH', back_image_url: 'https://example.com/cccd-back.jpg' },
  ]);

  // 3. Bank Accounts State
  const [bankAccounts, setBankAccounts] = useState<CustomerBankAccount[]>([
    { bank_code: 'TCB', bank_name: 'Techcombank', account_number: '', account_holder: '', bank_branch: '', is_default: true },
  ]);

  const BANK_NAMES: Record<string, string> = {
    TCB: 'Techcombank', VCB: 'Vietcombank', BIDV: 'BIDV', VPB: 'VPBank',
    ACB: 'ACB', MBB: 'MB',
  };

  // 3b. Sub Accounts State (HDSD tab Tiểu khoản giao dịch)
  const [subAccounts, setSubAccounts] = useState<{ acct_type: string; acc_kind: string; mxv_kind: string }[]>([]);

  // 4. Authorized Persons State
  const [authPersons, setAuthPersons] = useState<AuthorizedPerson[]>([]);

  // 5. Services & Commodities State
  const [isOnlineTrading, setIsOnlineTrading] = useState(true);
  const [isCallTrading, setIsCallTrading] = useState(true);
  const COMMODITY_GROUPS: { code: string; name: string; children: { code: string; name: string }[] }[] = [
    {
      code: 'AGRI', name: 'Nông Sản',
      children: [
        { code: 'ZC', name: 'Ngô CBOT' },
        { code: 'ZS', name: 'Đậu tương CBOT' },
        { code: 'ZW', name: 'Lúa mì CBOT' },
        { code: 'ZLE', name: 'Dầu đậu tương' },
      ],
    },
    {
      code: 'METAL', name: 'Kim Loại',
      children: [
        { code: 'SIL', name: 'Bạc' },
        { code: 'GC', name: 'Vàng' },
        { code: 'HG', name: 'Đồng' },
        { code: 'ALI', name: 'Nhôm' },
      ],
    },
    {
      code: 'ENERGY', name: 'Năng Lượng',
      children: [
        { code: 'CLE', name: 'Dầu thô WTI' },
        { code: 'NG', name: 'Khí tự nhiên' },
        { code: 'BZK', name: 'Xăng pha chế' },
      ],
    },
    {
      code: 'RAW', name: 'Nguyên Liệu Công Nghiệp',
      children: [
        { code: 'CCE', name: 'Cà phê' },
        { code: 'SB', name: 'Đường' },
        { code: 'CC', name: 'Ca cao' },
        { code: 'CT', name: 'Bông' },
      ],
    },
  ];
  const ALL_COMMODITY_CODES = COMMODITY_GROUPS.flatMap((g) => g.children.map((c) => c.code));
  const [selectedCommodities, setSelectedCommodities] = useState<string[]>(ALL_COMMODITY_CODES);

  const toggleCommodityGroup = (groupCode: string, checked: boolean) => {
    const group = COMMODITY_GROUPS.find((g) => g.code === groupCode);
    if (!group) return;
    const childCodes = group.children.map((c) => c.code);
    if (checked) {
      const merged = [...selectedCommodities];
      childCodes.forEach((c) => {
        if (!merged.includes(c)) merged.push(c);
      });
      setSelectedCommodities(merged);
    } else {
      setSelectedCommodities(selectedCommodities.filter((c) => !childCodes.includes(c)));
    }
  };

  const toggleCommodity = (code: string, checked: boolean) => {
    if (checked) {
      if (!selectedCommodities.includes(code)) {
        setSelectedCommodities([...selectedCommodities, code]);
      }
    } else {
      setSelectedCommodities(selectedCommodities.filter((c) => c !== code));
    }
  };

  const handleAddBankAccount = () => {
    setBankAccounts([
      ...bankAccounts,
      { bank_code: 'VCB', bank_name: 'Vietcombank', account_number: '', account_holder: fullName.toUpperCase(), bank_branch: '', is_default: false },
    ]);
  };

  const handleAddAuthPerson = () => {
    setAuthPersons([
      ...authPersons,
      { full_name: '', id_number: '', id_type: 'CCCD', relationship: 'Ủy quyền giao dịch', authorization_scope: 'Toàn phần' },
    ]);
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setErrorMessage('');
    setSuccessMessage('');

    if (!fullName.trim()) {
      setErrorMessage('Họ tên khách hàng không được để trống.');
      setActiveTab('GENERAL');
      return;
    }
    if (!idNumber.trim()) {
      setErrorMessage('Số giấy tờ / Mã số thuế không được để trống.');
      setActiveTab('GENERAL');
      return;
    }
    if (!email.trim() || !email.includes('@')) {
      setErrorMessage('Email không hợp lệ.');
      setActiveTab('GENERAL');
      return;
    }
    if (customerType === 'INDIVIDUAL' && dob) {
      const age = (Date.now() - new Date(dob).getTime()) / (365.25 * 24 * 3600 * 1000);
      if (age < 18) {
        setErrorMessage('KH cá nhân phải đủ 18 tuổi trở lên.');
        setActiveTab('GENERAL');
        return;
      }
    }
    if (customerType === 'CORPORATE' && !taxCode.trim()) {
      setErrorMessage('KH tổ chức bắt buộc nhập Mã số thuế.');
      setActiveTab('GENERAL');
      return;
    }
    if (isCallTrading && !/^\d{6}$/.test(callPin)) {
      setErrorMessage('GD qua điện thoại yêu cầu Mã PIN 6 số.');
      setActiveTab('GENERAL');
      return;
    }

    const session = getStoredSession();
    const userId = session?.user.id;

    const input: CreateCustomerInput = {
      customer_code: customerCode || undefined,
      full_name: fullName.trim(),
      gender,
      dob: toApiDate(dob),
      customer_type: customerType,
      resident_status: residentStatus,
      id_type: idType,
      id_number: idNumber.trim(),
      id_issue_date: toApiDate(idIssueDate),
      id_issue_place: idIssuePlace,
      tax_code: taxCode || undefined,
      nationality,
      email: email.trim(),
      phone_number: phoneNumber || undefined,
      address: address || undefined,
      mailing_address: mailingAddress || undefined,
      marital_status: married ? 'MARRIED' : 'SINGLE',
      call_pin: callPin || undefined,
      is_online_trading: isOnlineTrading,
      is_call_trading: isCallTrading,
    };

    setIsSubmitting(true);
    try {
      await createCustomer(input, userId);
      setIsSubmitting(false);
      setSuccessMessage('Tạo mới hồ sơ khách hàng thành công! Trạng thái hồ sơ: CHỜ DUYỆT KYC (Maker-Checker).');
      setTimeout(() => {
        router.push('/backoffice/customers');
      }, 1500);
    } catch (err) {
      setIsSubmitting(false);
      if (err instanceof UsersApiError) {
        const detail =
          err.code === 'ERR_CUST_001' ? `Dữ liệu không hợp lệ: ${err.message}` : err.message;
        setErrorMessage(err.traceId ? `${detail} (trace ${err.traceId})` : detail);
      } else {
        setErrorMessage('Không tạo được hồ sơ khách hàng. Vui lòng thử lại.');
      }
    }
  };

  return (
    <div className="bo-page">
      {/* Top Header */}
      <div className="bo-header-row bordered">
        <div>
          <div className="bo-crumb">
            <Link href="/backoffice/customers" className="bo-crumb">
              Quản lý Khách hàng
            </Link>
            <span>/</span>
            <span className="text-yellow-500 font-medium">Mở hồ sơ mới</span>
          </div>
          <h1 className="bo-h1">Đăng ký Mở Hồ Sơ Khách Hàng</h1>
        </div>
        <Link
          href="/backoffice/customers"
          className="bo-btn is-ghost"
        >
          Quay lại danh sách
        </Link>
      </div>

      {/* Tabs Header */}
      <div className="bo-tabs">
        <button
          type="button"
          onClick={() => setActiveTab('GENERAL')}
          className={`px-4 py-2.5 text-sm font-semibold rounded-t-lg transition-colors ${
            activeTab === 'GENERAL'
              ? 'bo-tab active'
              : 'bo-tab'
          }`}
        >
          1. Thông tin chung
        </button>
        <button
          type="button"
          onClick={() => setActiveTab('KYC')}
          className={`px-4 py-2.5 text-sm font-semibold rounded-t-lg transition-colors ${
            activeTab === 'KYC'
              ? 'bo-tab active'
              : 'bo-tab'
          }`}
        >
          2. Giấy tờ KYC
        </button>
        <button
          type="button"
          onClick={() => setActiveTab('BANK')}
          className={`px-4 py-2.5 text-sm font-semibold rounded-t-lg transition-colors ${
            activeTab === 'BANK'
              ? 'bo-tab active'
              : 'bo-tab'
          }`}
        >
          3. Tài khoản Ngân hàng
        </button>
        <button
          type="button"
          onClick={() => setActiveTab('SUBACCT')}
          className={`px-4 py-2.5 text-sm font-semibold rounded-t-lg transition-colors ${
            activeTab === 'SUBACCT'
              ? 'bo-tab active'
              : 'bo-tab'
          }`}
        >
          4. Tiểu Khoản Giao Dịch
        </button>
        <button
          type="button"
          onClick={() => setActiveTab('AUTH')}
          className={`px-4 py-2.5 text-sm font-semibold rounded-t-lg transition-colors ${
            activeTab === 'AUTH'
              ? 'bo-tab active'
              : 'bo-tab'
          }`}
        >
          5. Người Ủy quyền
        </button>
        <button
          type="button"
          onClick={() => setActiveTab('SERVICES')}
          className={`px-4 py-2.5 text-sm font-semibold rounded-t-lg transition-colors ${
            activeTab === 'SERVICES'
              ? 'bo-tab active'
              : 'bo-tab'
          }`}
        >
          6. Đăng ký Dịch vụ & Mặt hàng
        </button>
      </div>

      {errorMessage && (
        <div className="bo-banner is-err">
          {errorMessage}
        </div>
      )}

      {successMessage && (
        <div className="bo-banner is-ok">
          {successMessage}
        </div>
      )}

      <form onSubmit={handleSubmit} className="bo-card bo-stack-sm">
        {/* Tab 1: General Info */}
        {activeTab === 'GENERAL' && (
          <div className="bo-grid2">
            <div>
              <label className="bo-label">Loại Khách Hàng (*)</label>
              <select
                value={customerType}
                onChange={(e) => setCustomerType(e.target.value as CustomerType)}
                className="bo-field"
              >
                <option value="INDIVIDUAL">Cá nhân (Individual)</option>
                <option value="CORPORATE">Tổ chức / Doanh nghiệp (Corporate)</option>
              </select>
            </div>

            <div>
              <label className="bo-label">Cư trú (*)</label>
              <select
                value={residentStatus}
                onChange={(e) => setResidentStatus(e.target.value as ResidentStatus)}
                className="bo-field"
              >
                <option value="DOMESTIC">Trong nước (Domestic)</option>
                <option value="FOREIGN">Nước ngoài (Foreign)</option>
              </select>
            </div>

            <div>
              <label className="bo-label">Mã KH (tự sinh)</label>
              <div className="bo-row">
                <input type="text" value={customerCode} readOnly placeholder="Bấm Lấy mã" className="bo-field" />
                <button
                  type="button"
                  onClick={() => setCustomerCode(`C${Date.now().toString().slice(-6)}`)}
                  className="bo-btn is-sm is-ghost"
                >
                  Lấy mã
                </button>
              </div>
            </div>

            <div>
              <label className="bo-label">Số tài khoản lưu ký (tự sinh)</label>
              <div className="bo-row">
                <input type="text" value={custodyAccount} readOnly placeholder="Bấm Lấy số" className="bo-field" />
                <button
                  type="button"
                  onClick={() => setCustodyAccount(`045C${Date.now().toString().slice(-6)}`)}
                  className="bo-btn is-sm is-ghost"
                >
                  Lấy số
                </button>
              </div>
            </div>

            <div>
              <label className="bo-label">
                {customerType === 'INDIVIDUAL' ? 'Họ và Tên Khách Hàng (*)' : 'Tên Doanh Nghiệp (*)'}
              </label>
              <input
                type="text"
                value={fullName}
                onChange={(e) => setFullName(e.target.value)}
                placeholder={customerType === 'INDIVIDUAL' ? 'Ví dụ: Nguyễn Văn A' : 'Ví dụ: Công ty Cổ phần XNK Nông sản A'}
                className="bo-field"
              />
            </div>

            {customerType === 'INDIVIDUAL' && (
              <>
                <div>
                  <label className="bo-label">Giới tính</label>
                  <select
                    value={gender}
                    onChange={(e) => setGender(e.target.value)}
                    className="bo-field"
                  >
                    <option value="MALE">Nam</option>
                    <option value="FEMALE">Nữ</option>
                    <option value="OTHER">Khác</option>
                  </select>
                </div>
                <div>
                  <label className="bo-label">Ngày sinh (*)</label>
                  <input
                    type="date"
                    value={dob}
                    onChange={(e) => setDob(e.target.value)}
                    className="bo-field"
                  />
                </div>
              </>
            )}

            <div>
              <label className="bo-label">Loại Giấy Tờ (*)</label>
              <select
                value={idType}
                onChange={(e) => setIdType(e.target.value as IDType)}
                className="bo-field"
              >
                <option value="CCCD">Căn cước công dân (CCCD)</option>
                <option value="CMND">Chứng minh nhân dân (CMND)</option>
                <option value="PASSPORT">Hộ chiếu (Passport)</option>
                <option value="TAX_CODE">Mã số thuế / Giấy phép ĐKKD</option>
              </select>
            </div>

            <div>
              <label className="bo-label">Số Giấy Tờ / Mã Số Thuế (*)</label>
              <input
                type="text"
                value={idNumber}
                onChange={(e) => setIdNumber(e.target.value)}
                placeholder="Nhập số CCCD/CMND/MST"
                className="bo-field"
              />
            </div>

            <div>
              <label className="bo-label">Ngày cấp</label>
              <input
                type="date"
                value={idIssueDate}
                onChange={(e) => setIdIssueDate(e.target.value)}
                className="bo-field"
              />
            </div>

            <div>
              <label className="bo-label">Nơi cấp</label>
              <input
                type="text"
                value={idIssuePlace}
                onChange={(e) => setIdIssuePlace(e.target.value)}
                placeholder="Cục CSQLHC về TTXH..."
                className="bo-field"
              />
            </div>

            <div>
              <label className="bo-label">Mã số thuế {customerType === 'CORPORATE' ? '(*)' : ''}</label>
              <input
                type="text"
                value={taxCode}
                onChange={(e) => setTaxCode(e.target.value)}
                placeholder="Bắt buộc nếu KH tổ chức"
                className="bo-field"
              />
            </div>

            <div>
              <label className="bo-label">Thu thuế TNCN</label>
              <select
                value={withholdTax ? 'YES' : 'NO'}
                onChange={(e) => setWithholdTax(e.target.value === 'YES')}
                className="bo-field"
              >
                <option value="NO">Không</option>
                <option value="YES">Có</option>
              </select>
            </div>

            <div>
              <label className="bo-label">Tên quốc tế</label>
              <input
                type="text"
                value={intlName}
                onChange={(e) => setIntlName(e.target.value)}
                placeholder="Tên giao dịch quốc tế"
                className="bo-field"
              />
            </div>

            <div>
              <label className="bo-label">Email (*)</label>
              <input
                type="email"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                placeholder="khachhang@gmail.com"
                className="bo-field"
              />
            </div>

            <div>
              <label className="bo-label">Số Điện Thoại (*)</label>
              <input
                type="text"
                value={phoneNumber}
                onChange={(e) => setPhoneNumber(e.target.value)}
                placeholder="0901234567"
                className="bo-field"
              />
            </div>

            <div>
              <label className="bo-label">Số Điện Thoại 2</label>
              <input
                type="text"
                value={phoneNumber2}
                onChange={(e) => setPhoneNumber2(e.target.value)}
                placeholder="0912345678"
                className="bo-field"
              />
            </div>

            <div>
              <label className="bo-label">Mã PIN {isCallTrading ? '(*)' : ''}</label>
              <input
                type="password"
                inputMode="numeric"
                maxLength={6}
                value={callPin}
                onChange={(e) => setCallPin(e.target.value.replace(/\D/g, '').slice(0, 6))}
                placeholder="6 số (bắt buộc nếu GD qua điện thoại)"
                className="bo-field"
              />
            </div>

            <div>
              <label className="bo-label">Tình trạng hôn nhân</label>
              <select
                value={married ? 'YES' : 'NO'}
                onChange={(e) => setMarried(e.target.value === 'YES')}
                className="bo-field"
              >
                <option value="NO">Không</option>
                <option value="YES">Có</option>
              </select>
            </div>

            <div className="md:col-span-2">
              <label className="bo-label">Địa chỉ thường trú / Trụ sở chính</label>
              <input
                type="text"
                value={address}
                onChange={(e) => setAddress(e.target.value)}
                placeholder="Số nhà, Tên đường, Phường/Xã, Quận/Huyện, Tỉnh/TP"
                className="bo-field"
              />
            </div>

            <div className="md:col-span-2">
              <label className="bo-label">Địa chỉ gửi thư liên hệ</label>
              <input
                type="text"
                value={mailingAddress}
                onChange={(e) => setMailingAddress(e.target.value)}
                placeholder="Địa chỉ nhận thư (nếu khác địa chỉ trên)"
                className="bo-field"
              />
            </div>

            <div>
              <label className="bo-label">Quốc gia</label>
              <select
                value={country}
                onChange={(e) => setCountry(e.target.value)}
                className="bo-field"
              >
                <option value="234">234 – Viet Nam</option>
                <option value="1">1 – USA</option>
                <option value="81">81 – Japan</option>
                <option value="86">86 – China</option>
                <option value="60">60 – Malaysia</option>
              </select>
            </div>

            <div>
              <label className="bo-label">Tỉnh / Thành phố</label>
              <select
                value={province}
                onChange={(e) => setProvince(e.target.value)}
                className="bo-field"
              >
                <option value="">-- Chọn --</option>
                <option value="SG">TP. Hồ Chí Minh</option>
                <option value="HN">Hà Nội</option>
                <option value="DN">Đà Nẵng</option>
                <option value="CT">Cần Thơ</option>
                <option value="HP">Hải Phòng</option>
              </select>
            </div>

            <div>
              <label className="bo-label">Nhóm quản lý</label>
              <select
                value={manageGroup}
                onChange={(e) => setManageGroup(e.target.value)}
                className="bo-field"
              >
                <option value="">-- Chọn --</option>
                <option value="GRP_MB">Nhóm Miền Bắc</option>
                <option value="GRP_MT">Nhóm Miền Trung</option>
                <option value="GRP_MN">Nhóm Miền Nam</option>
                <option value="GRP_VIP">Nhóm VIP</option>
              </select>
            </div>

            <div>
              <label className="bo-label">Mô tả</label>
              <input
                type="text"
                value={description}
                onChange={(e) => setDescription(e.target.value)}
                placeholder="Mô tả hợp đồng"
                className="bo-field"
              />
            </div>

            <div>
              <label className="bo-label">Trạng thái tài khoản (tự động)</label>
              <input type="text" value="Mới tạo" disabled className="bo-field" />
            </div>

            <div>
              <label className="bo-label">Trạng thái tài khoản MXV (tự động)</label>
              <input type="text" value="Chưa có" disabled className="bo-field" />
            </div>
          </div>
        )}

        {/* Tab 2: KYC Documents */}
        {activeTab === 'KYC' && (
          <div className="bo-stack-sm">
            <h3 className="bo-h3">Đính kèm Ảnh/Tài liệu Định danh KYC</h3>
            <div className="bo-grid2">
              <div className="bo-well bo-stack-xs">
                <div className="bo-h3">Mặt trước Giấy tờ KYC</div>
                <input
                  type="text"
                  placeholder="URL Ảnh mặt trước (https://...)"
                  value={documents[0]?.front_image_url || ''}
                  onChange={(e) => {
                    const updated = [...documents];
                    updated[0].front_image_url = e.target.value;
                    setDocuments(updated);
                  }}
                  className="bo-field"
                />
                <div className="bo-well bo-center-text">
                  {documents[0]?.front_image_url ? 'Đã liên kết ảnh mặt trước' : 'Xem trước ảnh mặt trước'}
                </div>
              </div>

              <div className="bo-well bo-stack-xs">
                <div className="bo-h3">Mặt sau Giấy tờ KYC</div>
                <input
                  type="text"
                  placeholder="URL Ảnh mặt sau (https://...)"
                  value={documents[1]?.back_image_url || ''}
                  onChange={(e) => {
                    const updated = [...documents];
                    updated[1].back_image_url = e.target.value;
                    setDocuments(updated);
                  }}
                  className="bo-field"
                />
                <div className="bo-well bo-center-text">
                  {documents[1]?.back_image_url ? 'Đã liên kết ảnh mặt sau' : 'Xem trước ảnh mặt sau'}
                </div>
              </div>
            </div>
          </div>
        )}

        {/* Tab 3: Bank Accounts */}
        {activeTab === 'BANK' && (
          <div className="bo-stack-sm">
            <div className="bo-between">
              <h3 className="bo-h3">Tài Khoản Ngân Hàng Thụ Hưởng (Rút Tiền)</h3>
              <button
                type="button"
                onClick={handleAddBankAccount}
                className="bo-btn is-sm is-ghost"
              >
                + Thêm Ngân Hàng
              </button>
            </div>

            {bankAccounts.map((b, idx) => (
              <div key={idx} className="bo-well bo-grid3">
                <div>
                  <label className="bo-label">Số Tài Khoản *</label>
                  <input
                    type="text"
                    placeholder="1903..."
                    value={b.account_number}
                    onChange={(e) => {
                      const updated = [...bankAccounts];
                      updated[idx].account_number = e.target.value;
                      setBankAccounts(updated);
                    }}
                    className="bo-field"
                  />
                </div>
                <div>
                  <label className="bo-label">Chủ Tài Khoản *</label>
                  <input
                    type="text"
                    placeholder="NGUYEN VAN A"
                    value={b.account_holder}
                    onChange={(e) => {
                      const updated = [...bankAccounts];
                      updated[idx].account_holder = e.target.value;
                      setBankAccounts(updated);
                    }}
                    className="bo-field"
                  />
                </div>
                <div>
                  <label className="bo-label">Mã Ngân Hàng *</label>
                  <select
                    value={b.bank_code}
                    onChange={(e) => {
                      const updated = [...bankAccounts];
                      updated[idx].bank_code = e.target.value;
                      updated[idx].bank_name = BANK_NAMES[e.target.value] || e.target.value;
                      setBankAccounts(updated);
                    }}
                    className="bo-field"
                  >
                    {Object.entries(BANK_NAMES).map(([code, bankName]) => (
                      <option key={code} value={code}>{code} - {bankName}</option>
                    ))}
                  </select>
                </div>
                <div>
                  <label className="bo-label">Tên Ngân Hàng (tự động)</label>
                  <input
                    type="text"
                    value={b.bank_name}
                    readOnly
                    className="bo-field"
                  />
                </div>
                <div>
                  <label className="bo-label">Chi Nhánh NH</label>
                  <input
                    type="text"
                    placeholder="Chi nhánh..."
                    value={b.bank_branch || ''}
                    onChange={(e) => {
                      const updated = [...bankAccounts];
                      updated[idx].bank_branch = e.target.value;
                      setBankAccounts(updated);
                    }}
                    className="bo-field"
                  />
                </div>
              </div>
            ))}
          </div>
        )}

        {/* Tab 4: Sub Accounts */}
        {activeTab === 'SUBACCT' && (
          <div className="bo-stack-sm">
            <div className="bo-between">
              <h3 className="bo-h3">Tiểu Khoản Giao Dịch Muốn Mở</h3>
              <button
                type="button"
                onClick={() => setSubAccounts([...subAccounts, { acct_type: 'MARGIN', acc_kind: 'STANDARD', mxv_kind: 'STANDARD' }])}
                className="bo-btn is-sm is-ghost"
              >
                + Thêm Tiểu Khoản
              </button>
            </div>

            {subAccounts.length === 0 ? (
              <div className="bo-well bo-empty">
                Chưa có tiểu khoản. Nhấn nút "+ Thêm Tiểu Khoản" để khai báo.
              </div>
            ) : (
              subAccounts.map((s, idx) => (
                <div key={idx} className="bo-well bo-grid3">
                  <div>
                    <label className="bo-label">Loại TKGD muốn mở *</label>
                    <select
                      value={s.acct_type}
                      onChange={(e) => {
                        const updated = [...subAccounts];
                        updated[idx].acct_type = e.target.value;
                        setSubAccounts(updated);
                      }}
                      className="bo-field"
                    >
                      <option value="MARGIN">Tài khoản Ký quỹ (M)</option>
                      <option value="TRADING">Tài khoản Giao dịch (T)</option>
                    </select>
                  </div>
                  <div>
                    <label className="bo-label">Loại hình *</label>
                    <select
                      value={s.acc_kind}
                      onChange={(e) => {
                        const updated = [...subAccounts];
                        updated[idx].acc_kind = e.target.value;
                        setSubAccounts(updated);
                      }}
                      className="bo-field"
                    >
                      <option value="STANDARD">Sàn tiêu chuẩn</option>
                      <option value="LME">LME</option>
                      <option value="SPREAD">Spread</option>
                      <option value="NANO">Nano-sized</option>
                    </select>
                  </div>
                  <div>
                    <label className="bo-label">Loại hình MXV *</label>
                    <select
                      value={s.mxv_kind}
                      onChange={(e) => {
                        const updated = [...subAccounts];
                        updated[idx].mxv_kind = e.target.value;
                        setSubAccounts(updated);
                      }}
                      className="bo-field"
                    >
                      <option value="STANDARD">Sàn tiêu chuẩn</option>
                      <option value="LME">LME</option>
                      <option value="SPREAD">Spread</option>
                      <option value="NANO">Nano-sized</option>
                    </select>
                  </div>
                  <div>
                    <label className="bo-label">&nbsp;</label>
                    <button
                      type="button"
                      onClick={() => setSubAccounts(subAccounts.filter((_, i) => i !== idx))}
                      className="bo-btn is-sm is-danger"
                    >
                      Xóa
                    </button>
                  </div>
                </div>
              ))
            )}
          </div>
        )}

        {/* Tab 5: Authorized Persons */}
        {activeTab === 'AUTH' && (
          <div className="bo-stack-sm">
            <div className="bo-between">
              <h3 className="bo-h3">Danh Sách Người Được Ủy Quyền Giao Dịch</h3>
              <button
                type="button"
                onClick={handleAddAuthPerson}
                className="bo-btn is-sm is-ghost"
              >
                + Thêm Người Ủy Quyền
              </button>
            </div>

            {authPersons.length === 0 ? (
              <div className="bo-well bo-empty">
                Chưa có người được ủy quyền. Nhấn nút "+ Thêm Người Ủy Quyền" để đăng ký.
              </div>
            ) : (
              authPersons.map((a, idx) => (
                <div key={idx} className="bo-well bo-grid3">
                  <div>
                    <label className="bo-label">Họ tên Người Ủy Quyền</label>
                    <input
                      type="text"
                      placeholder="Nguyễn Văn B"
                      value={a.full_name}
                      onChange={(e) => {
                        const updated = [...authPersons];
                        updated[idx].full_name = e.target.value;
                        setAuthPersons(updated);
                      }}
                      className="bo-field"
                    />
                  </div>
                  <div>
                    <label className="bo-label">Số CCCD / CMND</label>
                    <input
                      type="text"
                      placeholder="0123456789..."
                      value={a.id_number}
                      onChange={(e) => {
                        const updated = [...authPersons];
                        updated[idx].id_number = e.target.value;
                        setAuthPersons(updated);
                      }}
                      className="bo-field"
                    />
                  </div>
                  <div>
                    <label className="bo-label">Phạm vi ủy quyền</label>
                    <input
                      type="text"
                      value={a.authorization_scope}
                      onChange={(e) => {
                        const updated = [...authPersons];
                        updated[idx].authorization_scope = e.target.value;
                        setAuthPersons(updated);
                      }}
                      className="bo-field"
                    />
                  </div>
                </div>
              ))
            )}
          </div>
        )}

        {/* Tab 5: Services & Commodities */}
        {activeTab === 'SERVICES' && (
          <div className="bo-page">
            <div className="bo-stack-xs">
              <h3 className="bo-h3">Đăng Ký Kênh Giao Dịch</h3>
              <div className="bo-row">
                <label className="bo-row">
                  <input
                    type="checkbox"
                    checked={isOnlineTrading}
                    onChange={(e) => setIsOnlineTrading(e.target.checked)}
                    className="bo-check"
                  />
                  <span className="bo-h3">Giao dịch Trực tuyến (Web / App Mobile)</span>
                </label>
                <label className="bo-row">
                  <input
                    type="checkbox"
                    checked={isCallTrading}
                    onChange={(e) => setIsCallTrading(e.target.checked)}
                    className="bo-check"
                  />
                  <span className="bo-h3">Giao dịch Qua Điện thoại (Call Trading với Call PIN)</span>
                </label>
              </div>
            </div>

            <div className="bo-stack-xs">
              <h3 className="bo-h3">Đăng Ký Nhóm Mặt Hàng Hàng Hóa MXV</h3>
              <div className="bo-grid2">
                {COMMODITY_GROUPS.map((group) => {
                  const childCodes = group.children.map((c) => c.code);
                  const allChecked = childCodes.every((c) => selectedCommodities.includes(c));
                  return (
                    <div key={group.code} className="bo-well bo-stack-2xs">
                      <label className="bo-row">
                        <input
                          type="checkbox"
                          checked={allChecked}
                          onChange={(e) => toggleCommodityGroup(group.code, e.target.checked)}
                          className="bo-check"
                        />
                        <span className="bo-h3">{group.name}</span>
                      </label>
                      {group.children.map((item) => (
                        <label key={item.code} className="bo-row" style={{ paddingLeft: 24 }}>
                          <input
                            type="checkbox"
                            checked={selectedCommodities.includes(item.code)}
                            onChange={(e) => toggleCommodity(item.code, e.target.checked)}
                            className="bo-check"
                          />
                          <span className="bo-sub-sm">{item.code} - {item.name}</span>
                        </label>
                      ))}
                    </div>
                  );
                })}
              </div>
            </div>
          </div>
        )}

        {/* Footer Actions */}
        <div className="bo-between">
          <Link
            href="/backoffice/customers"
            className="bo-btn is-ghost"
          >
            Hủy bỏ
          </Link>

          <button
            type="submit"
            disabled={isSubmitting}
            className="bo-btn is-primary"
          >
            {isSubmitting ? 'Đang lưu hồ sơ...' : 'Tạo Hồ Sơ & Gửi Duyệt KYC'}
          </button>
        </div>
      </form>
    </div>
  );
}
