'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import { CustomerType, ResidentStatus, IDType, KYCDocument, CustomerBankAccount, AuthorizedPerson } from '@/types/customer';
import { UsersApiError, type TradingTermsInput, type SignatureInput, type SmsEmailInput } from '@/lib/customersApi';

type Tab =
  | 'GENERAL'
  | 'TERMS'
  | 'COMMODITY'
  | 'BANK'
  | 'ONLINESVC'
  | 'AUTH'
  | 'SIGNATURE'
  | 'KYC'
  | 'SMSEMAIL'
  | 'SUBACCT';

/** Thứ tự tab khớp ảnh user (09-60): 8 tab chi tiết ngay sau "1. Thông tin chung", SUBACCT giữ cuối. */
const TAB_ORDER: { id: Tab; label: string }[] = [
  { id: 'GENERAL', label: '1. Thông tin chung' },
  { id: 'TERMS', label: 'Điều khoản giao dịch' },
  { id: 'COMMODITY', label: 'Đăng ký giao dịch hàng hóa' },
  { id: 'BANK', label: 'Chuyển tiền trực tiếp' },
  { id: 'ONLINESVC', label: 'TT đăng ký ĐTVC trực tuyến' },
  { id: 'AUTH', label: 'TT người ủy quyền' },
  { id: 'SIGNATURE', label: 'Chữ ký' },
  { id: 'KYC', label: 'CCCD' },
  { id: 'SMSEMAIL', label: 'Đăng ký nhận SMS, Email' },
  { id: 'SUBACCT', label: 'Tiểu Khoản Giao Dịch' },
];

type CustomerFormProps = {
  initialData?: {
    customerType?: CustomerType;
    customerCode?: string;
    custodyAccount?: string;
    fullName?: string;
    gender?: string;
    dob?: string;
    residentStatus?: ResidentStatus;
    idType?: IDType;
    idNumber?: string;
    idIssueDate?: string;
    idIssuePlace?: string;
    taxCode?: string;
    withholdTax?: boolean;
    intlName?: string;
    nationality?: string;
    email?: string;
    phoneNumber?: string;
    phoneNumber2?: string;
    address?: string;
    mailingAddress?: string;
    callPin?: string;
    married?: boolean;
    country?: string;
    province?: string;
    manageGroup?: string;
    description?: string;
    documents?: KYCDocument[];
    bankAccounts?: CustomerBankAccount[];
    subAccounts?: { acct_type: string; acc_kind: string; mxv_kind: string }[];
    authPersons?: AuthorizedPerson[];
    isOnlineTrading?: boolean;
    isCallTrading?: boolean;
    selectedCommodities?: string[];
    /** 09-61: prefill từ detail (trading_terms[0] / signatures ACTIVE / sms_email[0]). */
    terms?: TradingTermsInput;
    signaturePreviewUrl?: string;
    smsEmail?: SmsEmailInput;
  };
  onSave: (data: CustomerFormData) => Promise<void> | void;
  /** Thông báo thành công riêng cho từng route (tạo mới / cập nhật). */
  successMessage?: string;
  /** Nhãn nút submit riêng cho từng route. */
  submitLabel?: string;
};

/** Blob dữ liệu form CustomerForm gửi lên route wrapper (tạo mới / cập nhật). */
export type CustomerFormData = {
  tab: Tab;
  customerType: CustomerType;
  customerCode: string;
  fullName: string;
  gender: string;
  dob: string;
  residentStatus: ResidentStatus;
  idType: IDType;
  idNumber: string;
  idIssueDate: string;
  idIssuePlace: string;
  taxCode: string;
  nationality: string;
  email: string;
  phoneNumber: string;
  address: string;
  mailingAddress: string;
  callPin: string;
  married: boolean;
  country: string;
  manageGroup: string;
  description: string;
  documents: KYCDocument[];
  bankAccounts: CustomerBankAccount[];
  subAccounts: { acct_type: string; acc_kind: string; mxv_kind: string }[];
  authPersons: AuthorizedPerson[];
  isOnlineTrading: boolean;
  isCallTrading: boolean;
  selectedCommodities: string[];
  /** 09-61: 3 tab phụ mới — persist qua backend (trading_terms / upload chữ ký / sms_email). */
  tradingTerms: TradingTermsInput[];
  signatures: SignatureInput[];
  smsEmails: SmsEmailInput[];
};

const BANK_NAMES: Record<string, string> = {
  TCB: 'Techcombank', VCB: 'Vietcombank', BIDV: 'BIDV', VPB: 'VPBank',
  ACB: 'ACB', MBB: 'MB',
};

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
      { code: 'CC', name: 'Ca cocoa' },
      { code: 'CT', name: 'Bông' },
    ],
  },
];
const ALL_COMMODITY_CODES = COMMODITY_GROUPS.flatMap((g) => g.children.map((c) => c.code));

/** 09-61: mã hàng hóa → nhóm DB (chuẩn comment entity: NONG_SAN/KIM_LOAI/…). */
const VN_BY_GROUP: Record<string, string> = {
  AGRI: 'NONG_SAN', METAL: 'KIM_LOAI', ENERGY: 'NANG_LUONG', RAW: 'NGUYEN_LIEU',
};
export const COMMODITY_CODE_GROUP: Record<string, string> = Object.fromEntries(
  COMMODITY_GROUPS.flatMap((g) => g.children.map((c) => [c.code, VN_BY_GROUP[g.code] || 'NONG_SAN']))
);

/** 09-61: selectedCommodities (mã) → rows đăng ký entity gửi backend. */
export function commoditiesFromCodes(codes: string[]): { commodity_group: string; commodity_code: string }[] {
  return codes.map((code) => ({ commodity_group: COMMODITY_CODE_GROUP[code] || 'NONG_SAN', commodity_code: code }));
}

export default function CustomerForm({ initialData = {}, onSave, successMessage: successMessageProp, submitLabel }: CustomerFormProps) {
  // Tab state
  const [activeTab, setActiveTab] = useState<Tab>('GENERAL');
  const [errorMessage, setErrorMessage] = useState('');
  const [successMessage, setSuccessMessage] = useState('');
  const [isSubmitting, setIsSubmitting] = useState(false);

  // 1. General Info State
  const [customerType, setCustomerType] = useState<CustomerType>(initialData?.customerType || 'INDIVIDUAL');
  const [customerCode, setCustomerCode] = useState(initialData?.customerCode || '');
  const [custodyAccount, setCustodyAccount] = useState(initialData?.custodyAccount || '');
  const [fullName, setFullName] = useState(initialData?.fullName || '');
  const [gender, setGender] = useState(initialData?.gender || 'OTHER');
  const [dob, setDob] = useState(initialData?.dob || '1995-01-01');
  const [residentStatus, setResidentStatus] = useState<ResidentStatus>(initialData?.residentStatus || 'DOMESTIC');
  const [idType, setIdType] = useState<IDType>(initialData?.idType || 'CCCD');
  const [idNumber, setIdNumber] = useState(initialData?.idNumber || '');
  const [idIssueDate, setIdIssueDate] = useState(initialData?.idIssueDate || '2021-01-01');
  const [idIssuePlace, setIdIssuePlace] = useState(initialData?.idIssuePlace || 'Cục CSQLHC về TTXH');
  const [taxCode, setTaxCode] = useState(initialData?.taxCode || '');
  const [withholdTax, setWithholdTax] = useState(!!initialData?.withholdTax);
  const [intlName, setIntlName] = useState(initialData?.intlName || '');
  const [nationality, setNationality] = useState(initialData?.nationality || 'Việt Nam');
  const [email, setEmail] = useState(initialData?.email || '');
  const [phoneNumber, setPhoneNumber] = useState(initialData?.phoneNumber || '');
  const [phoneNumber2, setPhoneNumber2] = useState(initialData?.phoneNumber2 || '');
  const [address, setAddress] = useState(initialData?.address || '');
  const [mailingAddress, setMailingAddress] = useState(initialData?.mailingAddress || '');
  const [callPin, setCallPin] = useState(initialData?.callPin || '');
  const [married, setMarried] = useState(!!initialData?.married);
  const [country, setCountry] = useState(initialData?.country || '234');
  const [province, setProvince] = useState(initialData?.province || '');
  const [manageGroup, setManageGroup] = useState(initialData?.manageGroup || '');
  const [description, setDescription] = useState(initialData?.description || '');

  // 2. KYC Documents State
  const [documents, setDocuments] = useState<KYCDocument[]>(
    initialData?.documents?.length
      ? initialData.documents
      : [
          { doc_type: 'CCCD_FRONT', doc_number: '', issue_place: 'Cục CSQLHC về TTXH', front_image_url: '' },
          { doc_type: 'CCCD_BACK', doc_number: '', issue_place: 'Cục CSQLHC về TTXH', back_image_url: '' },
        ]
  );

  // 3. Bank Accounts State
  const [bankAccounts, setBankAccounts] = useState<CustomerBankAccount[]>(
    initialData?.bankAccounts?.length
      ? initialData.bankAccounts
      : [
          { bank_code: 'TCB', bank_name: 'Techcombank', account_number: '', account_holder: '', bank_branch: '', is_default: true },
        ]
  );

  // 3b. Sub Accounts State
  const [subAccounts, setSubAccounts] = useState<{ acct_type: string; acc_kind: string; mxv_kind: string }[]>(initialData?.subAccounts || []);

  // 4. Authorized Persons State
  const [authPersons, setAuthPersons] = useState<AuthorizedPerson[]>(initialData?.authPersons || []);

  // 5. Services & Commodities State
  const [isOnlineTrading, setIsOnlineTrading] = useState(!!initialData?.isOnlineTrading);
  const [isCallTrading, setIsCallTrading] = useState(!!initialData?.isCallTrading);
  const [selectedCommodities, setSelectedCommodities] = useState<string[]>(
    initialData?.selectedCommodities?.length ? initialData.selectedCommodities : ALL_COMMODITY_CODES
  );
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

  // 6. Terms / Signature / SmsEmail (09-60 capture, 09-61 persist).
  const [terms, setTerms] = useState<TradingTermsInput>(
    initialData?.terms || {
      agreed_terms: false,
      agreed_privacy: false,
      agreed_mxv_sharing: false,
      effective_date: '',
      expiry_date: '',
    }
  );
  const [signature, setSignature] = useState<SignatureInput>(
    initialData?.signaturePreviewUrl ? { previewUrl: initialData.signaturePreviewUrl } : {}
  );
  const [smsEmail, setSmsEmail] = useState<SmsEmailInput>(
    initialData?.smsEmail || {
      channel: 'SMS',
      template_code: '',
      recipient: initialData?.email || '',
      content: '',
      is_active: true,
    }
  );

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setErrorMessage('');
    setSuccessMessage('');

    const data: CustomerFormData = {
      tab: activeTab,
      customerType,
      customerCode,
      fullName,
      gender,
      dob,
      residentStatus,
      idType,
      idNumber,
      idIssueDate,
      idIssuePlace,
      taxCode,
      nationality,
      email,
      phoneNumber,
      address,
      mailingAddress,
      callPin,
      married,
      country,
      manageGroup,
      description,
      documents,
      bankAccounts,
      subAccounts,
      authPersons,
      isOnlineTrading,
      isCallTrading,
      selectedCommodities,
      tradingTerms: [terms],
      // Chỉ gửi chữ ký khi user chọn file mới — preview URL từ prefill không
      // phải dữ liệu cần upload lại (customer_signatures giữ dòng cũ).
      signatures: signature.file ? [signature] : [],
      smsEmails: [smsEmail],
    };

    if (!data.fullName.trim()) {
      setErrorMessage('Họ tên khách hàng không được để trống.');
      setActiveTab('GENERAL');
      return;
    }
    if (!data.idNumber.trim()) {
      setErrorMessage('Số giấy tờ / Mã số thuế không được để trống.');
      setActiveTab('GENERAL');
      return;
    }
    if (!data.email.trim() || !data.email.includes('@')) {
      setErrorMessage('Email không hợp lệ.');
      setActiveTab('GENERAL');
      return;
    }
    if (data.customerType === 'INDIVIDUAL' && data.dob) {
      const age = (Date.now() - new Date(data.dob).getTime()) / (365.25 * 24 * 3600 * 1000);
      if (age < 18) {
        setErrorMessage('KH cá nhân phải đủ 18 tuổi trở lên.');
        setActiveTab('GENERAL');
        return;
      }
    }
    if (data.customerType === 'CORPORATE' && !data.taxCode.trim()) {
      setErrorMessage('KH tổ chức bắt buộc nhập Mã số thuế.');
      setActiveTab('GENERAL');
      return;
    }
    if (data.isCallTrading && !/^\d{6}$/.test(data.callPin)) {
      setErrorMessage('GD qua điện thoại yêu cầu Mã PIN 6 số.');
      setActiveTab('GENERAL');
      return;
    }

    setIsSubmitting(true);
    try {
      await onSave(data);
      setSuccessMessage(successMessageProp || 'Lưu hồ sơ khách hàng thành công!');
    } catch (err) {
      if (err instanceof UsersApiError) {
        const detail =
          err.code === 'ERR_CUST_001' ? `Dữ liệu không hợp lệ: ${err.message}` : err.message;
        setErrorMessage(err.traceId ? `${detail} (trace ${err.traceId})` : detail);
      } else {
        setErrorMessage('Không lưu được hồ sơ khách hàng. Vui lòng thử lại.');
      }
    } finally {
      setIsSubmitting(false);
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
            <span>{activeTab === 'GENERAL' ? 'Mở hồ sơ mới' : 'Cập nhật thông tin'}</span>
          </div>
          <h1 className="bo-h1">{activeTab === 'GENERAL' ? 'Đăng ký Mở Hồ sơ Khách Hàng' : 'Cập nhật Thông tin Khách hàng'}</h1>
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
        {TAB_ORDER.map((t) => (
          <button
            key={t.id}
            type="button"
            onClick={() => setActiveTab(t.id)}
            className={`px-4 py-2.5 text-sm font-semibold rounded-t-lg transition-colors ${
              activeTab === t.id ? 'bo-tab active' : 'bo-tab'
            }`}
          >
            {t.label}
          </button>
        ))}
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

      <form onSubmit={(e) => void handleSubmit(e)} className="bo-card bo-stack-sm">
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
                className="bo.field"
              />
            </div>

            <div>
              <label className="bo-label">Mã số thuế {customerType === 'CORPORATE' ? '(*)' : ''}</label>
              <input
                type="text"
                value={taxCode}
                onChange={(e) => setTaxCode(e.target.value)}
                placeholder="Bắt buộc nếu KH tổ chức"
                className="bo.field"
              />
            </div>

            <div>
              <label className="bo-label">Thu thuế TNCN</label>
              <select
                value={withholdTax ? 'YES' : 'NO'}
                onChange={(e) => setWithholdTax(e.target.value === 'YES')}
                className="bo.field"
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
                className="bo.field"
              />
            </div>

            <div>
              <label className="bo-label">Email (*)</label>
              <input
                type="email"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                placeholder="khachhang@gmail.com"
                className="bo.field"
              />
            </div>

            <div>
              <label className="bo-label">Số Điện Thoại (*)</label>
              <input
                type="text"
                value={phoneNumber}
                onChange={(e) => setPhoneNumber(e.target.value)}
                placeholder="0901234567"
                className="bo.field"
              />
            </div>

            <div>
              <label className="bo-label">Số Điện Thoại 2</label>
              <input
                type="text"
                value={phoneNumber2}
                onChange={(e) => setPhoneNumber2(e.target.value)}
                placeholder="0912345678"
                className="bo.field"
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
                className="bo.field"
              />
            </div>

            <div>
              <label className="bo-label">Tình trạng hôn nhân</label>
              <select
                value={married ? 'YES' : 'NO'}
                onChange={(e) => setMarried(e.target.value === 'YES')}
                className="bo.field"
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
                className="bo.field"
              />
            </div>

            <div className="md:col-span-2">
              <label className="bo-label">Địa chỉ gửi thư liên hệ</label>
              <input
                type="text"
                value={mailingAddress}
                onChange={(e) => setMailingAddress(e.target.value)}
                placeholder="Địa chỉ nhận thư (nếu khác địa chỉ trên)"
                className="bo.field"
              />
            </div>

            <div>
              <label className="bo-label">Quốc gia</label>
              <select
                value={country}
                onChange={(e) => setCountry(e.target.value)}
                className="bo.field"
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
                className="bo.field"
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
                className="bo.field"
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
                className="bo.field"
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
                  className="bo.field"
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
                  className="bo.field"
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
                onClick={() => setBankAccounts([...bankAccounts, { bank_code: 'VCB', bank_name: 'Vietcombank', account_number: '', account_holder: fullName.toUpperCase(), bank_branch: '', is_default: false }])}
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
                    className="bo.field"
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
                    className="bo.field"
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
                    className="bo.field"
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
                    className="bo.field"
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
                    className="bo.field"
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
                      className="bo.field"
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
                      className="bo.field"
                    >
                      <option value="STANDARD">Sân tiêu chuẩn</option>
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
                      className="bo.field"
                    >
                      <option value="STANDARD">Sân tiêu chuẩn</option>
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
                onClick={() => setAuthPersons([...authPersons, { full_name: '', id_number: '', id_type: 'CCCD', relationship: 'Ủy quyền giao dịch', authorization_scope: 'Toàn phần' }])}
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
                    <label className="bo-label">Họ tên Người Uyết Quyền</label>
                    <input
                      type="text"
                      placeholder="Nguyễn Văn B"
                      value={a.full_name}
                      onChange={(e) => {
                        const updated = [...authPersons];
                        updated[idx].full_name = e.target.value;
                        setAuthPersons(updated);
                      }}
                      className="bo.field"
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
                      className="bo.field"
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
                      className="bo.field"
                    />
                  </div>
                </div>
              ))
            )}
          </div>
        )}

        {/* Tab: Điều khoản giao dịch (09-60 — capture only, persist = 09-61) */}
        {activeTab === 'TERMS' && (
          <div className="bo-stack-sm">
            <h3 className="bo-h3">Điều khoản giao dịch</h3>
            <label className="bo-row">
              <input
                type="checkbox"
                checked={terms.agreed_terms}
                onChange={(e) => setTerms({ ...terms, agreed_terms: e.target.checked })}
                className="bo-check"
              />
              <span>Đồng ý Điều khoản giao dịch</span>
            </label>
            <label className="bo-row">
              <input
                type="checkbox"
                checked={terms.agreed_privacy}
                onChange={(e) => setTerms({ ...terms, agreed_privacy: e.target.checked })}
                className="bo-check"
              />
              <span>Đồng ý Điều khoản bảo mật</span>
            </label>
            <label className="bo-row">
              <input
                type="checkbox"
                checked={terms.agreed_mxv_sharing}
                onChange={(e) => setTerms({ ...terms, agreed_mxv_sharing: e.target.checked })}
                className="bo-check"
              />
              <span>Đồng ý chia sẻ dữ liệu MXV</span>
            </label>
            <div className="bo-grid2">
              <div>
                <label className="bo-label">Ngày hiệu lực</label>
                <input
                  type="date"
                  value={terms.effective_date}
                  onChange={(e) => setTerms({ ...terms, effective_date: e.target.value })}
                  className="bo-field"
                />
              </div>
              <div>
                <label className="bo-label">Ngày hết hiệu lực</label>
                <input
                  type="date"
                  value={terms.expiry_date}
                  onChange={(e) => setTerms({ ...terms, expiry_date: e.target.value })}
                  className="bo-field"
                />
              </div>
            </div>
          </div>
        )}

        {/* Tab: Đăng ký giao dịch hàng hóa (tách từ SERVICES — logic cha/con giữ nguyên) */}
        {activeTab === 'COMMODITY' && (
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
        )}

        {/* Tab: TT đăng ký ĐTVC trực tuyến (tách từ SERVICES) */}
        {activeTab === 'ONLINESVC' && (
          <div className="bo-stack-xs">
            <h3 className="bo-h3">Đăng Kê Kênh Giao Dịch</h3>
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
        )}

        {/* Tab: Chữ ký (09-60 — capture only, persist = 09-61) */}
        {activeTab === 'SIGNATURE' && (
          <div className="bo-stack-sm">
            <h3 className="bo-h3">Chữ ký khách hàng</h3>
            <div>
              <label className="bo-label">Ảnh chữ ký</label>
              <input
                type="file"
                accept="image/*"
                onChange={(e) => {
                  const file = e.target.files?.[0];
                  if (!file) return;
                  setSignature({
                    file,
                    previewUrl: URL.createObjectURL(file),
                    uploaded_at: new Date().toISOString(),
                  });
                }}
                className="bo-field"
              />
            </div>
            {signature.previewUrl && (
              // eslint-disable-next-line @next/next/no-img-element
              <img
                src={signature.previewUrl}
                alt="Xem trước chữ ký"
                style={{ maxWidth: 320, maxHeight: 160 }}
                className="bo-well"
              />
            )}
            <div className="bo-sub-sm">
              {signature.uploaded_at
                ? `Đã tải lên lúc ${new Date(signature.uploaded_at).toLocaleString('vi-VN')}`
                : 'Chưa tải ảnh chữ ký.'}
            </div>
          </div>
        )}

        {/* Tab: Đăng ký nhận SMS, Email (09-60 — capture only, persist = 09-61) */}
        {activeTab === 'SMSEMAIL' && (
          <div className="bo-stack-sm">
            <h3 className="bo-h3">Đăng ký nhận SMS, Email</h3>
            <div className="bo-grid2">
              <div>
                <label className="bo-label">Kênh</label>
                <select
                  value={smsEmail.channel}
                  onChange={(e) => setSmsEmail({ ...smsEmail, channel: e.target.value as 'SMS' | 'EMAIL' })}
                  className="bo-field"
                >
                  <option value="SMS">SMS</option>
                  <option value="EMAIL">Email</option>
                </select>
              </div>
              <div>
                <label className="bo-label">Mã mẫu thông báo</label>
                <input
                  type="text"
                  placeholder="VD: ORDER_FILL_01"
                  value={smsEmail.template_code}
                  onChange={(e) => setSmsEmail({ ...smsEmail, template_code: e.target.value })}
                  className="bo-field"
                />
              </div>
              <div>
                <label className="bo-label">Người nhận</label>
                <input
                  type="text"
                  placeholder="Số điện thoại / email khách hàng"
                  value={smsEmail.recipient}
                  onChange={(e) => setSmsEmail({ ...smsEmail, recipient: e.target.value })}
                  className="bo-field"
                />
              </div>
              <div>
                <label className="bo-label">&nbsp;</label>
                <label className="bo-row">
                  <input
                    type="checkbox"
                    checked={smsEmail.is_active}
                    onChange={(e) => setSmsEmail({ ...smsEmail, is_active: e.target.checked })}
                    className="bo-check"
                  />
                  <span>Kích hoạt nhận thông báo</span>
                </label>
              </div>
            </div>
            <div>
              <label className="bo-label">Nội dung</label>
              <textarea
                rows={4}
                placeholder="Nội dung mẫu gửi cho khách hàng"
                value={smsEmail.content}
                onChange={(e) => setSmsEmail({ ...smsEmail, content: e.target.value })}
                className="bo-field"
              />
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
            {isSubmitting ? 'Đang lưu hồ sơ...' : submitLabel || 'Tạo Hồ Sơ & Gửi Duyệt KYC'}
          </button>
        </div>
      </form>
    </div>
  );
}