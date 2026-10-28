'use client';

import React, { useEffect, useState } from 'react';
import Link from 'next/link';
import { usePathname, useRouter, useSearchParams } from 'next/navigation';
import { CustomerType, ResidentStatus, IDType, KYCDocument, CustomerBankAccount, AuthorizedPerson } from '@/types/customer';
import { UsersApiError, getOnlineServices, registerOnlineService, deleteOnlineService, lookupCustomerByIdNumber, type OnlineService, type SignatureInput, type SmsEmailInput, type SubAccount } from '@/lib/customersApi';
import { getStoredSession } from '@/lib/authApi';
import { SubAccountsPanel } from '../SubAccountsPanel';

type Tab =
  | 'GENERAL'
  | 'COMMODITY'
  | 'BANK'
  | 'ONLINESVC'
  | 'AUTH'
  | 'SIGNATURE'
  | 'KYC'
  | 'SMSEMAIL'
  | 'SUBACCT';

/** Thứ tự tab theo 09-62: Thông tin chung đầu, SUBACCT #2, TERMS đã gỡ. */
const TAB_ORDER: { id: Tab; label: string }[] = [
  { id: 'GENERAL', label: 'Thông tin chung' },
  { id: 'SUBACCT', label: 'Tiểu Khoản Giao Dịch' },
  { id: 'COMMODITY', label: 'Đăng ký giao dịch hàng hóa' },
  { id: 'BANK', label: 'Chuyển tiền trực tiếp' },
  { id: 'ONLINESVC', label: 'TT đăng ký ĐTVC trực tuyến' },
  { id: 'AUTH', label: 'TT người ủy quyền' },
  { id: 'SIGNATURE', label: 'Chữ ký' },
  { id: 'KYC', label: 'CCCD' },
  { id: 'SMSEMAIL', label: 'Đăng ký nhận SMS, Email' },
];

export type CustomerFormProps = {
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
    /** 09-62: buffer local (create) hoặc seed từ detail.sub_accounts (edit). */
    subAccounts?: SubAccount[];
    authPersons?: AuthorizedPerson[];
    isOnlineTrading?: boolean;
    isCallTrading?: boolean;
    selectedCommodities?: string[];
    /** 09-61: prefill từ detail (signatures ACTIVE / sms_email[0]). */
    signaturePreviewUrl?: string;
    smsEmail?: SmsEmailInput;
  };
  onSave: (data: CustomerFormData) => Promise<void> | void;
  /** Thông báo thành công riêng cho từng route (tạo mới / cập nhật). */
  successMessage?: string;
  /** Nhãn nút submit riêng cho từng route. */
  submitLabel?: string;
  /** 09-62: có customerId ⇒ SUBACCT panel chạy mode server (CRUD thật). */
  customerId?: string;
  /** 09-62: local buffer rows đẩy lên parent (create page flush sau khi tạo KH). */
  onSubAccountsChange?: (rows: SubAccount[]) => void;
  /** 09-62: server mode CRUD xong ⇒ parent reload detail. */
  onSubAccountsChanged?: () => void;
  /** 09-66: màn Xem — fieldset disabled toàn form, 0 nút ghi. */
  readOnly?: boolean;
  /** 09-66: nút bổ sung bên phải header (Lịch sử duyệt / Thay đổi thông tin). */
  headerActions?: React.ReactNode;
  /** 09-66: slot ngay dưới header, trên tabs (status row full-width). */
  topSlot?: React.ReactNode;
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
  /** 09-62: SubAccount entity — create page flush buffer sau khi tạo KH. */
  subAccounts: SubAccount[];
  authPersons: AuthorizedPerson[];
  isOnlineTrading: boolean;
  isCallTrading: boolean;
  selectedCommodities: string[];
  /** 09-61: tab phụ mới — persist qua backend (upload chữ ký / sms_email). */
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

export default function CustomerForm({
  initialData = {},
  onSave,
  successMessage: successMessageProp,
  submitLabel,
  customerId,
  onSubAccountsChange,
  onSubAccountsChanged,
  readOnly = false,
  headerActions,
  topSlot,
}: CustomerFormProps) {
  // 09-67: tab khởi tạo từ URL ?tab=<TAB_ID> (thiếu/không hợp lệ → GENERAL).
  const searchParams = useSearchParams();
  const router = useRouter();
  const pathname = usePathname();
  const [activeTab, setActiveTab] = useState<Tab>(() => {
    const t = searchParams.get('tab');
    return TAB_ORDER.find((x) => x.id === t)?.id ?? 'GENERAL';
  });
  // 09-67: đồng bộ tab đang chọn lên URL — replace để back = rời route,
  // phủ toàn bộ ~25 call site setActiveTab mà không sửa call site nào.
  useEffect(() => {
    const urlTab = searchParams.get('tab');
    const current = TAB_ORDER.find((x) => x.id === urlTab)?.id ?? 'GENERAL';
    if (current !== activeTab) {
      router.replace(`${pathname}?tab=${activeTab}`, { scroll: false });
    }
  }, [activeTab, searchParams, router, pathname]);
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

  // 3b. Sub Accounts State (09-62: buffer local SubAccount[] — panel push via onLocalChange)
  const [subAccounts, setSubAccounts] = useState<SubAccount[]>(initialData?.subAccounts || []);
  // 09-62: sync khi parent silent/full reload detail (edit mode) — rows prop mới từ initialData.
  useEffect(() => {
    setSubAccounts(initialData?.subAccounts || []);
  }, [initialData?.subAccounts]);

  // 4. Authorized Persons State
  const [authPersons, setAuthPersons] = useState<AuthorizedPerson[]>(initialData?.authPersons || []);

  // 09-66-FIX3: xác nhận xóa block tab BANK/AUTH (styled modal)
  const [pendingDelete, setPendingDelete] = useState<{ kind: 'bank' | 'auth'; idx: number } | null>(null);

  // 5. Services & Commodities State
  // isOnlineTrading/isCallTrading: giữ giá trị từ initialData, không còn UI toggle (09-64).
  const [isOnlineTrading] = useState(!!initialData?.isOnlineTrading);
  const [isCallTrading] = useState(!!initialData?.isCallTrading);

  // 5b. Online services (09-64): 4 checkbox synced qua /online-services API.
  const ONLINE_SVC_OPTIONS = [
    { type: 'TRADE_INQUIRY', label: 'Tra cứu giao dịch' },
    { type: 'CONDITIONAL_ORDER', label: 'Đặt lệnh điều kiện' },
    { type: 'PLACE_ORDER', label: 'Đặt lệnh' },
    { type: 'TRANSFER', label: 'Chuyển tiền' },
  ] as const;
  const [onlineSvcServer, setOnlineSvcServer] = useState<OnlineService[]>([]);
  const [onlineChecked, setOnlineChecked] = useState<Record<string, boolean>>({});

  useEffect(() => {
    if (!customerId) return;
    let cancelled = false;
    void (async () => {
      try {
        const session = getStoredSession();
        const svcs = await getOnlineServices(customerId, session?.user.id);
        if (cancelled) return;
        setOnlineSvcServer(svcs);
        const checked: Record<string, boolean> = {};
        ONLINE_SVC_OPTIONS.forEach((o) => {
          checked[o.type] = svcs.some((s) => s.service_type === o.type && s.status === 'ACTIVE');
        });
        setOnlineChecked(checked);
      } catch {
        /* fetch fail → checkbox unchecked */
      }
    })();
    return () => { cancelled = true; };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [customerId]);

  /** Sync 4 checkbox ↔ online_services. Gọi từ handleSubmit sau khi Lưu thành công. */
  const syncOnlineServices = async () => {
    if (!customerId) return;
    const session = getStoredSession();
    const uid = session?.user.id;
    const toAdd = ONLINE_SVC_OPTIONS.filter((o) => onlineChecked[o.type] && !onlineSvcServer.some((s) => s.service_type === o.type && s.status === 'ACTIVE'));
    const toRemove = onlineSvcServer.filter((s) => s.status === 'ACTIVE' && ONLINE_SVC_OPTIONS.some((o) => o.type === s.service_type) && !onlineChecked[s.service_type]);
    for (const svc of toAdd) {
      await registerOnlineService(customerId, { customer_id: customerId, service_type: svc.type, auth_method: 'PIN', status: 'ACTIVE' }, uid);
    }
    for (const svc of toRemove) {
      await deleteOnlineService(customerId, svc.id, uid);
    }
    if (toAdd.length > 0 || toRemove.length > 0) {
      const svcs = await getOnlineServices(customerId, uid);
      setOnlineSvcServer(svcs);
    }
  };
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

  // 6. Signature / SmsEmail (09-60 capture, 09-61 persist).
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
    if (readOnly) return;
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
    // 09-65: validate người ủy quyền trước khi submit (bắt buộc theo HDSD).
    for (const p of data.authPersons) {
      if (!p.full_name.trim() || !p.id_number.trim() || !p.id_issue_place?.trim() || !p.effective_date || !p.expiry_date) {
        setErrorMessage('Người ủy quyền: họ tên, CCCD, nơi cấp, ngày hiệu lực và hết hiệu lực là bắt buộc.');
        setActiveTab('AUTH');
        return;
      }
      if (p.expiry_date && p.effective_date && p.expiry_date <= p.effective_date) {
        setErrorMessage('Người ủy quyền: ngày hết hiệu lực phải sau ngày hiệu lực.');
        setActiveTab('AUTH');
        return;
      }
    }

    setIsSubmitting(true);
    try {
      await onSave(data);
      // 09-64: sync 4 checkbox online-services sau khi Lưu thành công (edit mode).
      try {
        await syncOnlineServices();
      } catch {
        /* online-services sync fail không chặn save chính */
      }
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
            <span>{readOnly ? 'Xem hồ sơ' : activeTab === 'GENERAL' ? 'Mở hồ sơ mới' : 'Cập nhật thông tin'}</span>
          </div>
          <h1 className="bo-h1">
            {readOnly
              ? initialData?.fullName || 'Hồ sơ khách hàng'
              : activeTab === 'GENERAL'
                ? 'Đăng ký Mở Hồ sơ Khách Hàng'
                : 'Cập nhật Thông tin Khách hàng'}
          </h1>
        </div>
        <div className="bo-row">
          {headerActions}
          <Link
            href="/backoffice/customers"
            className="bo-btn is-ghost"
          >
            Quay lại danh sách
          </Link>
        </div>
      </div>

      {topSlot}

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
        <fieldset disabled={readOnly} className="bo-fs-flat">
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
                <div className="bo-right" style={{ gridColumn: '1 / -1' }}>
                  <button
                    type="button"
                    className="bo-btn is-sm is-danger"
                    onClick={() => setPendingDelete({ kind: 'bank', idx })}
                  >
                    Xóa
                  </button>
                </div>
              </div>
            ))}
          </div>
        )}

        {/* Tab: Tiểu Khoản Giao Dịch (09-62 — CRUD thật tái sử dụng 09-57) */}
        {activeTab === 'SUBACCT' && (
          <SubAccountsPanel
            customerId={customerId}
            rows={subAccounts}
            mode={customerId ? 'server' : 'local'}
            readonly={readOnly}
            onLocalChange={(rows) => {
              setSubAccounts(rows);
              onSubAccountsChange?.(rows);
            }}
            onChanged={onSubAccountsChanged}
          />
        )}

        {/* Tab 5: Authorized Persons — 09-65: 9 field HDSD + auto-fill theo CCCD */}
        {activeTab === 'AUTH' && (
          <div className="bo-stack-sm">
            <div className="bo-between">
              <h3 className="bo-h3">Danh Sách Người Được Ủy Quyền Giao Dịch</h3>
              <button
                type="button"
                onClick={() =>
                  setAuthPersons([
                    ...authPersons,
                    {
                      full_name: '',
                      id_number: '',
                      id_type: 'CCCD',
                      relationship: 'Ủy quyền giao dịch',
                      customer_code_ref: '',
                      phone_number: '',
                      address: '',
                      id_issue_place: '',
                      id_issue_date: '',
                      effective_date: '',
                      expiry_date: '',
                    },
                  ])
                }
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
                    <label className="bo-label">Số CCCD / CMND *</label>
                    <input
                      type="text"
                      placeholder="0123456789..."
                      value={a.id_number}
                      onChange={(e) => {
                        const updated = [...authPersons];
                        updated[idx].id_number = e.target.value;
                        setAuthPersons(updated);
                      }}
                      onBlur={async (e) => {
                        // Auto-fill hệ thống theo CCCD (ACTIVE) — 09-65.
                        const idNum = e.target.value.trim();
                        if (!idNum) return;
                        const hit = await lookupCustomerByIdNumber(idNum);
                        if (!hit) return;
                        const updated = [...authPersons];
                        if (hit.full_name && !updated[idx].full_name) updated[idx].full_name = hit.full_name;
                        if (hit.phone_number && !updated[idx].phone_number) updated[idx].phone_number = hit.phone_number;
                        if (hit.address && !updated[idx].address) updated[idx].address = hit.address;
                        if (hit.id_issue_place && !updated[idx].id_issue_place) updated[idx].id_issue_place = hit.id_issue_place;
                        if (hit.id_issue_date && !updated[idx].id_issue_date) updated[idx].id_issue_date = hit.id_issue_date;
                        if (hit.customer_code_ref && !updated[idx].customer_code_ref) updated[idx].customer_code_ref = hit.customer_code_ref;
                        setAuthPersons(updated);
                      }}
                      className="bo-field"
                    />
                  </div>
                  <div>
                    <label className="bo-label">Mã KH tham chiếu</label>
                    <input
                      type="text"
                      value={a.customer_code_ref ?? ''}
                      onChange={(e) => {
                        const updated = [...authPersons];
                        updated[idx].customer_code_ref = e.target.value;
                        setAuthPersons(updated);
                      }}
                      className="bo-field"
                    />
                  </div>
                  <div>
                    <label className="bo-label">Số điện thoại</label>
                    <input
                      type="text"
                      value={a.phone_number ?? ''}
                      onChange={(e) => {
                        const updated = [...authPersons];
                        updated[idx].phone_number = e.target.value;
                        setAuthPersons(updated);
                      }}
                      className="bo-field"
                    />
                  </div>
                  <div>
                    <label className="bo-label">Địa chỉ</label>
                    <input
                      type="text"
                      value={a.address ?? ''}
                      onChange={(e) => {
                        const updated = [...authPersons];
                        updated[idx].address = e.target.value;
                        setAuthPersons(updated);
                      }}
                      className="bo-field"
                    />
                  </div>
                  <div>
                    <label className="bo-label">Nơi cấp *</label>
                    <input
                      type="text"
                      value={a.id_issue_place ?? ''}
                      onChange={(e) => {
                        const updated = [...authPersons];
                        updated[idx].id_issue_place = e.target.value;
                        setAuthPersons(updated);
                      }}
                      className="bo-field"
                    />
                  </div>
                  <div>
                    <label className="bo-label">Ngày cấp *</label>
                    <input
                      type="date"
                      value={a.id_issue_date ?? ''}
                      onChange={(e) => {
                        const updated = [...authPersons];
                        updated[idx].id_issue_date = e.target.value;
                        setAuthPersons(updated);
                      }}
                      className="bo-field"
                    />
                  </div>
                  <div>
                    <label className="bo-label">Ngày hiệu lực *</label>
                    <input
                      type="date"
                      value={a.effective_date ?? ''}
                      onChange={(e) => {
                        const updated = [...authPersons];
                        updated[idx].effective_date = e.target.value;
                        setAuthPersons(updated);
                      }}
                      className="bo-field"
                    />
                  </div>
                  <div>
                    <label className="bo-label">Ngày hết hiệu lực *</label>
                    <input
                      type="date"
                      value={a.expiry_date ?? ''}
                      onChange={(e) => {
                        const updated = [...authPersons];
                        updated[idx].expiry_date = e.target.value;
                        setAuthPersons(updated);
                      }}
                      className="bo-field"
                    />
                  </div>
                  <div className="bo-right" style={{ gridColumn: '1 / -1' }}>
                    <button
                      type="button"
                      className="bo-btn is-sm is-danger"
                      onClick={() => setPendingDelete({ kind: 'auth', idx })}
                    >
                      Xóa
                    </button>
                  </div>
                </div>
              ))
            )}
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

        {/* Tab: TT đăng ký ĐTVC trực tuyến (09-64 — 4 checkbox, lưu qua "Lưu thay đổi") */}
        {activeTab === 'ONLINESVC' && (
          <div className="bo-stack-xs">
            <h3 className="bo-h3">Đăng Kê Kênh Giao Dịch</h3>
            {!customerId && (
              <div className="bo-sub-sm">Lưu hồ sơ trước để đăng ký dịch vụ trực tuyến.</div>
            )}
            <div className="bo-row" style={{ gap: 24, flexWrap: 'wrap' }}>
              {ONLINE_SVC_OPTIONS.map((opt) => (
                <label key={opt.type} className="bo-row" style={{ gap: 6 }}>
                  <input
                    type="checkbox"
                    className="bo-check"
                    disabled={!customerId}
                    checked={!!onlineChecked[opt.type]}
                    onChange={(e) => setOnlineChecked((prev) => ({ ...prev, [opt.type]: e.target.checked }))}
                  />
                  <span>{opt.label}</span>
                </label>
              ))}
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

        {/* Footer Actions — hidden in readOnly (view page has header back link) */}
        {!readOnly && (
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
        )}
        </fieldset>
      </form>

      {/* 09-66-FIX3: modal xác nhận xóa block BANK/AUTH */}
      {pendingDelete && (
        <div className="modal-overlay" onClick={() => setPendingDelete(null)}>
          <div className="modal-card" onClick={(e) => e.stopPropagation()}>
            <h3 className="bo-title">Xác nhận xóa</h3>
            <p className="bo-micro">
              {pendingDelete.kind === 'bank'
                ? 'Xoá tài khoản ngân hàng này khỏi hồ sơ?'
                : 'Xoá người được ủy quyền này?'}
            </p>
            <div className="bo-row">
              <button type="button" onClick={() => setPendingDelete(null)} className="bo-btn is-sm is-ghost">Hủy</button>
              <button
                type="button"
                className="bo-btn is-sm is-danger"
                onClick={() => {
                  if (!pendingDelete) return;
                  if (pendingDelete.kind === 'bank') {
                    setBankAccounts((arr) => arr.filter((_, i) => i !== pendingDelete.idx));
                  } else {
                    setAuthPersons((arr) => arr.filter((_, i) => i !== pendingDelete.idx));
                  }
                  setPendingDelete(null);
                }}
              >
                Xóa
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}