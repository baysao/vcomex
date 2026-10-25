'use client';

/**
 * 09-56 — form 29 trường "Thông tin chung" dùng CHUNG cho:
 *   • `/backoffice/customers/create` (mode="create": có nút @ sinh mã, 2 nút submit)
 *   • `/backoffice/customers/[id]` tab "Thông tin chung" (mode="edit": lưu full-replace)
 *
 * 09-56-FIX — thêm mode="view" (mặc định của màn chi tiết): mọi input `readOnly`,
 * mọi select `disabled` ⇒ chỉ đọc thật, không có nút ghi. Sửa chỉ vào bằng `?edit=1`.
 *
 * Một nguồn duy nhất cho shape field ⇒ thêm/bớt trường chỉ sửa một chỗ. State do
 * page giữ (`values` + `onChange(patch)`), component này chỉ render.
 *
 * House FDS v2.0: 0 hex, 0 inline-style màu (guard `web_style_guard_test.go`).
 *
 * Khác biệt theo mode (D2 của 09-56):
 *   • `@` chỉ hiện ở create (mã KH / số TK đã tồn tại khi sửa).
 *   • Mã PIN `disabled` khi sửa — `entity.Customer.CallPIN` là `json:"-"` nên PUT
 *     không nhận PIN; server giữ PIN cũ. Đổi PIN cần endpoint riêng (backlog).
 */

import React from 'react';
import type { CreateCustomerInput, Customer, CustomerType, UpdateCustomerInput } from '@/lib/customersApi';

export type CustomerFormMode = 'create' | 'edit' | 'view';

/** 29 trường Thông tin chung (spec L590-620). */
export interface CustomerFormValues {
  customerType: CustomerType;
  customerCode: string;
  custodyAccount: string;
  fullName: string;
  gender: string;
  dob: string;
  residentStatus: string;
  idType: string;
  idNumber: string;
  idIssueDate: string;
  idIssuePlace: string;
  taxCode: string;
  withholdTax: boolean;
  intlName: string;
  nationality: string;
  email: string;
  phoneNumber: string;
  phoneNumber2: string;
  address: string;
  mailingAddress: string;
  callPin: string;
  isCallTrading: boolean;
  isOnlineTrading: boolean;
  married: boolean;
  country: string;
  province: string;
  manageGroup: string;
  description: string;
}

export const EMPTY_FORM: CustomerFormValues = {
  customerType: 'INDIVIDUAL',
  customerCode: '',
  custodyAccount: '',
  fullName: '',
  gender: 'OTHER',
  dob: '',
  residentStatus: 'DOMESTIC',
  idType: 'CCCD',
  idNumber: '',
  idIssueDate: '',
  idIssuePlace: '',
  taxCode: '',
  withholdTax: false,
  intlName: '',
  nationality: 'Việt Nam',
  email: '',
  phoneNumber: '',
  phoneNumber2: '',
  address: '',
  mailingAddress: '',
  callPin: '',
  isCallTrading: false,
  isOnlineTrading: true,
  married: false,
  country: '234',
  province: '',
  manageGroup: '',
  description: '',
};

/** Loại giấy tờ theo spec L599 — backend không enum, lưu nguyên giá trị. */
const ID_TYPE_OPTIONS = [
  { value: 'CCCD', label: 'Căn cước công dân (CCCD)' },
  { value: 'CMND', label: 'Chứng minh nhân dân (CMND)' },
  { value: 'GPLD', label: 'Giấy phép kinh doanh' },
  { value: 'PASSPORT', label: 'Hộ chiếu (Passport)' },
  { value: 'TRADING_CODE', label: 'Trading code' },
  { value: 'OTHER', label: 'Khác' },
] as const;

const PROVINCES = [
  { value: '', label: '-- Chọn --' },
  { value: 'SG', label: 'TP. Hồ Chí Minh' },
  { value: 'HN', label: 'Hà Nội' },
  { value: 'DN', label: 'Đà Nẵng' },
  { value: 'CT', label: 'Cần Thơ' },
  { value: 'HP', label: 'Hải Phòng' },
] as const;

const toApiDate = (value: string): string | undefined => {
  const date = value.trim();
  if (!date) return undefined;
  return date.includes('T') ? date : `${date}T00:00:00Z`;
};

/** `<input type="date">` chỉ nhận YYYY-MM-DD; server trả RFC3339. */
const toInputDate = (value?: string): string => (value ? value.slice(0, 10) : '');

/** Hồ sơ server → giá trị form (dùng cho tab "Thông tin chung"). */
export function customerToForm(c: Customer): CustomerFormValues {
  return {
    customerType: c.customer_type,
    customerCode: c.customer_code ?? '',
    custodyAccount: c.custody_account ?? '',
    fullName: c.full_name ?? '',
    gender: c.gender || 'OTHER',
    dob: toInputDate(c.dob),
    residentStatus: c.resident_status || 'DOMESTIC',
    idType: c.id_type || 'CCCD',
    idNumber: c.id_number ?? '',
    idIssueDate: toInputDate(c.id_issue_date),
    idIssuePlace: c.id_issue_place ?? '',
    taxCode: c.tax_code ?? '',
    withholdTax: !!c.tax_withholding,
    intlName: c.intl_name ?? '',
    nationality: c.nationality ?? 'Việt Nam',
    email: c.email ?? '',
    phoneNumber: c.phone_number ?? '',
    phoneNumber2: c.phone_number2 ?? '',
    address: c.address ?? '',
    mailingAddress: c.mailing_address ?? '',
    callPin: '',
    isCallTrading: !!c.is_call_trading,
    isOnlineTrading: !!c.is_online_trading,
    married: c.marital_status === 'MARRIED',
    country: '234',
    province: c.province ?? '',
    manageGroup: c.careby_group_id ?? '',
    description: c.description ?? '',
  };
}

export function formToCreateInput(v: CustomerFormValues, submitGd: boolean): CreateCustomerInput {
  return {
    customer_code: v.customerCode.trim() || undefined,
    custody_account: v.custodyAccount.trim() || undefined,
    full_name: v.fullName.trim(),
    intl_name: v.intlName.trim() || undefined,
    gender: v.gender,
    dob: toApiDate(v.dob),
    customer_type: v.customerType,
    resident_status: v.residentStatus,
    id_type: v.idType,
    id_number: v.idNumber.trim(),
    id_issue_date: toApiDate(v.idIssueDate),
    id_issue_place: v.idIssuePlace.trim() || undefined,
    tax_code: v.taxCode.trim() || undefined,
    tax_withholding: v.withholdTax,
    nationality: v.nationality,
    email: v.email.trim(),
    phone_number: v.phoneNumber.trim() || undefined,
    phone_number2: v.phoneNumber2.trim() || undefined,
    address: v.address.trim() || undefined,
    mailing_address: v.mailingAddress.trim() || undefined,
    marital_status: v.married ? 'MARRIED' : 'SINGLE',
    province: v.province || undefined,
    careby_group_id: v.manageGroup || undefined,
    description: v.description.trim() || undefined,
    call_pin: v.callPin || undefined,
    is_online_trading: v.isOnlineTrading,
    is_call_trading: v.isCallTrading,
    submit_gd: submitGd,
  };
}

/** Không gửi `call_pin`/`submit_gd` (server không nhận PIN qua PUT — xem header file). */
export function formToUpdateInput(v: CustomerFormValues): UpdateCustomerInput {
  return {
    customer_code: v.customerCode.trim() || undefined,
    custody_account: v.custodyAccount.trim() || undefined,
    full_name: v.fullName.trim(),
    intl_name: v.intlName.trim() || undefined,
    gender: v.gender,
    dob: toApiDate(v.dob),
    customer_type: v.customerType,
    resident_status: v.residentStatus,
    id_type: v.idType,
    id_number: v.idNumber.trim(),
    id_issue_date: toApiDate(v.idIssueDate),
    id_issue_place: v.idIssuePlace.trim() || undefined,
    tax_code: v.taxCode.trim() || undefined,
    tax_withholding: v.withholdTax,
    nationality: v.nationality,
    email: v.email.trim(),
    phone_number: v.phoneNumber.trim() || undefined,
    phone_number2: v.phoneNumber2.trim() || undefined,
    address: v.address.trim() || undefined,
    mailing_address: v.mailingAddress.trim() || undefined,
    marital_status: v.married ? 'MARRIED' : 'SINGLE',
    province: v.province || undefined,
    careby_group_id: v.manageGroup || undefined,
    description: v.description.trim() || undefined,
    is_online_trading: v.isOnlineTrading,
    is_call_trading: v.isCallTrading,
  };
}

export function validateCustomerForm(v: CustomerFormValues, mode: CustomerFormMode): string | null {
  if (!v.fullName.trim()) return 'Họ tên khách hàng không được để trống.';
  if (!v.idNumber.trim()) return 'Số giấy tờ không được để trống.';
  if (!v.email.trim() || !v.email.includes('@')) return 'Email không hợp lệ.';
  if (v.customerType === 'INDIVIDUAL' && v.dob) {
    const age = (Date.now() - new Date(v.dob).getTime()) / (365.25 * 24 * 3600 * 1000);
    if (age < 18) return 'KH cá nhân phải đủ 18 tuổi trở lên.';
  }
  if (v.customerType === 'CORPORATE' && !v.taxCode.trim()) return 'KH tổ chức bắt buộc nhập Mã số thuế.';
  // Sửa hồ sơ không đặt được PIN (server giữ PIN cũ) ⇒ không chặn theo PIN.
  if (mode === 'create' && v.isCallTrading && !/^\d{6}$/.test(v.callPin)) {
    return 'GD qua điện thoại yêu cầu Mã PIN 6 số.';
  }
  return null;
}

export function CustomerGeneralInfoForm({
  values,
  onChange,
  mode,
  onGenerateCode,
  onGenerateCustody,
  statusLabel,
  mxvLabel,
}: {
  values: CustomerFormValues;
  onChange: (patch: Partial<CustomerFormValues>) => void;
  mode: CustomerFormMode;
  onGenerateCode?: () => void;
  onGenerateCustody?: () => void;
  statusLabel: string;
  mxvLabel: string;
}) {
  const isCreate = mode === 'create';
  const isView = mode === 'view';
  const p = isCreate ? 'c' : 'e';

  return (
    <div className="bo-grid4">
      <div>
        <label htmlFor={`${p}-code`} className="bo-label">Mã KH</label>
        <div className="bo-row">
          <input
            id={`${p}-code`}
            type="text"
            value={values.customerCode}
            onChange={(e) => onChange({ customerCode: e.target.value })}
            placeholder="Bấm @ để sinh mã"
            className="bo-field" readOnly={isView}
            maxLength={64}
          />
          {isCreate && (
            <button type="button" onClick={onGenerateCode} className="bo-btn is-ghost" title="Sinh mã KH KH000001" aria-label="Sinh mã KH">@</button>
          )}
        </div>
      </div>

      <div>
        <label htmlFor={`${p}-name`} className="bo-label">Họ tên (*)</label>
        <input id={`${p}-name`} type="text" value={values.fullName} onChange={(e) => onChange({ fullName: e.target.value })} className="bo-field" readOnly={isView} maxLength={255} placeholder="Nguyễn Văn A" required />
      </div>

      <div>
        <label htmlFor={`${p}-custody`} className="bo-label">Số tài khoản</label>
        <div className="bo-row">
          <input
            id={`${p}-custody`}
            type="text"
            value={values.custodyAccount}
            onChange={(e) => onChange({ custodyAccount: e.target.value })}
            placeholder="Bấm @ để sinh số TK"
            className="bo-field" readOnly={isView}
            maxLength={64}
          />
          {isCreate && (
            <button type="button" onClick={onGenerateCustody} className="bo-btn is-ghost" title="Sinh số lưu ký TK000001" aria-label="Sinh số lưu ký">@</button>
          )}
        </div>
      </div>

      <div>
        <label htmlFor={`${p}-gender`} className="bo-label">Giới tính</label>
        <select id={`${p}-gender`} value={values.gender} onChange={(e) => onChange({ gender: e.target.value })} className="bo-field" disabled={isView}>
          <option value="MALE">Nam</option>
          <option value="FEMALE">Nữ</option>
          <option value="OTHER">Khác</option>
        </select>
      </div>

      <div>
        <label htmlFor={`${p}-dob`} className="bo-label">Ngày sinh {values.customerType === 'INDIVIDUAL' ? '(*)' : ''}</label>
        <input id={`${p}-dob`} type="date" value={values.dob} onChange={(e) => onChange({ dob: e.target.value })} className="bo-field" readOnly={isView} />
      </div>

      <div>
        <label htmlFor={`${p}-resident`} className="bo-label">Loại hình khách hàng (*)</label>
        <select id={`${p}-resident`} value={values.residentStatus} onChange={(e) => onChange({ residentStatus: e.target.value })} className="bo-field" disabled={isView}>
          <option value="DOMESTIC">Trong nước</option>
          <option value="FOREIGN">Nước ngoài</option>
        </select>
      </div>

      <div>
        <label htmlFor={`${p}-type`} className="bo-label">Loại Khách hàng (*)</label>
        <select id={`${p}-type`} value={values.customerType} onChange={(e) => onChange({ customerType: e.target.value as CustomerType })} className="bo-field" disabled={isView}>
          <option value="INDIVIDUAL">Cá nhân</option>
          <option value="CORPORATE">Tổ chức</option>
        </select>
      </div>

      <div>
        <label htmlFor={`${p}-idtype`} className="bo-label">Loại giấy tờ (*)</label>
        <select id={`${p}-idtype`} value={values.idType} onChange={(e) => onChange({ idType: e.target.value })} className="bo-field" disabled={isView}>
          {ID_TYPE_OPTIONS.map((o) => (
            <option key={o.value} value={o.value}>{o.label}</option>
          ))}
        </select>
      </div>

      <div>
        <label htmlFor={`${p}-idnum`} className="bo-label">CMND/CCCD/Hộ chiếu (*)</label>
        <input id={`${p}-idnum`} type="text" value={values.idNumber} onChange={(e) => onChange({ idNumber: e.target.value })} className="bo-field" readOnly={isView} maxLength={32} placeholder="Số CCCD/CMND/Hộ chiếu" required />
      </div>

      <div>
        <label htmlFor={`${p}-issued`} className="bo-label">Ngày cấp</label>
        <input id={`${p}-issued`} type="date" value={values.idIssueDate} onChange={(e) => onChange({ idIssueDate: e.target.value })} className="bo-field" readOnly={isView} />
      </div>

      <div>
        <label htmlFor={`${p}-place`} className="bo-label">Nơi cấp</label>
        <input id={`${p}-place`} type="text" value={values.idIssuePlace} onChange={(e) => onChange({ idIssuePlace: e.target.value })} className="bo-field" readOnly={isView} maxLength={128} placeholder="Cục CSQLHC về TTXH..." />
      </div>

      <div>
        <label htmlFor={`${p}-tax`} className="bo-label">Mã số thuế {values.customerType === 'CORPORATE' ? '(*)' : ''}</label>
        <input id={`${p}-tax`} type="text" value={values.taxCode} onChange={(e) => onChange({ taxCode: e.target.value })} className="bo-field" readOnly={isView} maxLength={32} placeholder="Bắt buộc nếu KH tổ chức" />
      </div>

      <div>
        <label htmlFor={`${p}-withhold`} className="bo-label">Thu Thuế TNCN</label>
        <select id={`${p}-withhold`} value={values.withholdTax ? 'YES' : 'NO'} onChange={(e) => onChange({ withholdTax: e.target.value === 'YES' })} className="bo-field" disabled={isView}>
          <option value="NO">Không</option>
          <option value="YES">Có</option>
        </select>
      </div>

      <div>
        <label htmlFor={`${p}-intl`} className="bo-label">Tên quốc tế</label>
        <input id={`${p}-intl`} type="text" value={values.intlName} onChange={(e) => onChange({ intlName: e.target.value })} className="bo-field" readOnly={isView} maxLength={255} placeholder="Tên giao dịch quốc tế" />
      </div>

      <div>
        <label htmlFor={`${p}-email`} className="bo-label">Email (*)</label>
        <input id={`${p}-email`} type="email" value={values.email} onChange={(e) => onChange({ email: e.target.value })} className="bo-field" readOnly={isView} maxLength={255} placeholder="khachhang@gmail.com" required />
      </div>

      <div>
        <label htmlFor={`${p}-phone1`} className="bo-label">Số điện thoại 1</label>
        <input id={`${p}-phone1`} type="text" value={values.phoneNumber} onChange={(e) => onChange({ phoneNumber: e.target.value })} className="bo-field" readOnly={isView} maxLength={32} placeholder="0901234567" />
      </div>

      <div>
        <label htmlFor={`${p}-phone2`} className="bo-label">Số điện thoại 2</label>
        <input id={`${p}-phone2`} type="text" value={values.phoneNumber2} onChange={(e) => onChange({ phoneNumber2: e.target.value })} className="bo-field" readOnly={isView} maxLength={32} placeholder="0912345678" />
      </div>

      <div>
        <label htmlFor={`${p}-online`} className="bo-label">GD trực tuyến</label>
        <select id={`${p}-online`} value={values.isOnlineTrading ? 'YES' : 'NO'} onChange={(e) => onChange({ isOnlineTrading: e.target.value === 'YES' })} className="bo-field" disabled={isView}>
          <option value="YES">Có</option>
          <option value="NO">Không</option>
        </select>
      </div>

      <div>
        <label htmlFor={`${p}-call`} className="bo-label">GD qua điện thoại</label>
        <select id={`${p}-call`} value={values.isCallTrading ? 'YES' : 'NO'} onChange={(e) => onChange({ isCallTrading: e.target.value === 'YES' })} className="bo-field" disabled={isView}>
          <option value="NO">Không</option>
          <option value="YES">Có</option>
        </select>
      </div>

      <div>
        <label htmlFor={`${p}-pin`} className="bo-label">Mã PIN {isCreate && values.isCallTrading ? '(*)' : ''}</label>
        <input
          id={`${p}-pin`}
          type="password"
          inputMode="numeric"
          maxLength={6}
          value={values.callPin}
          onChange={(e) => onChange({ callPin: e.target.value.replace(/\D/g, '').slice(0, 6) })}
          className="bo-field"
          placeholder={isCreate ? '6 số (bắt buộc nếu GD qua ĐT)' : 'Chỉ khai ở màn tạo mới'}
          disabled={!isCreate}
        />
      </div>

      <div>
        <label htmlFor={`${p}-married`} className="bo-label">Tình trạng hôn nhân</label>
        <select id={`${p}-married`} value={values.married ? 'YES' : 'NO'} onChange={(e) => onChange({ married: e.target.value === 'YES' })} className="bo-field" disabled={isView}>
          <option value="NO">Không</option>
          <option value="YES">Có</option>
        </select>
      </div>

      <div className="md:col-span-2">
        <label htmlFor={`${p}-address`} className="bo-label">Địa chỉ</label>
        <input id={`${p}-address`} type="text" value={values.address} onChange={(e) => onChange({ address: e.target.value })} className="bo-field" readOnly={isView} maxLength={255} placeholder="Số nhà, Tên đường, Phường/Xã, Quận/Huyện, Tỉnh/TP" />
      </div>

      <div className="md:col-span-2">
        <label htmlFor={`${p}-mailing`} className="bo-label">Địa chỉ gửi thư liên hệ</label>
        <input id={`${p}-mailing`} type="text" value={values.mailingAddress} onChange={(e) => onChange({ mailingAddress: e.target.value })} className="bo-field" readOnly={isView} maxLength={255} placeholder="Địa chỉ nhận thư (nếu khác)" />
      </div>

      <div>
        <label htmlFor={`${p}-country`} className="bo-label">Quốc gia</label>
        <input id={`${p}-country`} type="text" value={values.country} readOnly className="bo-field" />
      </div>

      <div>
        <label htmlFor={`${p}-province`} className="bo-label">Tỉnh</label>
        <select id={`${p}-province`} value={values.province} onChange={(e) => onChange({ province: e.target.value })} className="bo-field" disabled={isView}>
          {PROVINCES.map((pr) => (
            <option key={pr.value} value={pr.value}>{pr.label}</option>
          ))}
        </select>
      </div>

      <div>
        <label htmlFor={`${p}-group`} className="bo-label">Nhóm quản lý</label>
        <input id={`${p}-group`} type="text" value={values.manageGroup} onChange={(e) => onChange({ manageGroup: e.target.value })} className="bo-field" readOnly={isView} maxLength={50} placeholder="ID nhóm Careby (vd. CAREBY_MB)" />
      </div>

      <div>
        <label htmlFor={`${p}-desc`} className="bo-label">Mô tả</label>
        <input id={`${p}-desc`} type="text" value={values.description} onChange={(e) => onChange({ description: e.target.value })} className="bo-field" readOnly={isView} maxLength={255} placeholder="Mô tả hợp đồng" />
      </div>

      <div>
        <label htmlFor={`${p}-status`} className="bo-label">Trạng thái tài khoản (tự động)</label>
        <input id={`${p}-status`} type="text" value={statusLabel} disabled className="bo-field" />
      </div>

      <div>
        <label htmlFor={`${p}-mxv`} className="bo-label">Trạng thái tài khoản MXV (tự động)</label>
        <input id={`${p}-mxv`} type="text" value={mxvLabel} disabled className="bo-field" />
      </div>
    </div>
  );
}
