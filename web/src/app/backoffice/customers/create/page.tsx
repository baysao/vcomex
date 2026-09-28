'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { CustomerType, ResidentStatus, IDType, KYCDocument, CustomerBankAccount, AuthorizedPerson } from '@/types/customer';

export default function CreateCustomerPage() {
  const router = useRouter();
  const [activeTab, setActiveTab] = useState<'GENERAL' | 'KYC' | 'BANK' | 'AUTH' | 'SERVICES'>('GENERAL');
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [successMessage, setSuccessMessage] = useState('');
  const [errorMessage, setErrorMessage] = useState('');

  // 1. General Info State
  const [customerType, setCustomerType] = useState<CustomerType>('INDIVIDUAL');
  const [fullName, setFullName] = useState('');
  const [gender, setGender] = useState('MALE');
  const [dob, setDob] = useState('1995-01-01');
  const [residentStatus, setResidentStatus] = useState<ResidentStatus>('DOMESTIC');
  const [idType, setIdType] = useState<IDType>('CCCD');
  const [idNumber, setIdNumber] = useState('');
  const [idIssueDate, setIdIssueDate] = useState('2021-01-01');
  const [idIssuePlace, setIdIssuePlace] = useState('Cục CSQLHC về TTXH');
  const [taxCode, setTaxCode] = useState('');
  const [nationality, setNationality] = useState('Việt Nam');
  const [email, setEmail] = useState('');
  const [phoneNumber, setPhoneNumber] = useState('');
  const [address, setAddress] = useState('');
  const [mailingAddress, setMailingAddress] = useState('');
  const [callPin, setCallPin] = useState('123456');

  // 2. KYC Documents State
  const [documents, setDocuments] = useState<KYCDocument[]>([
    { doc_type: 'CCCD_FRONT', doc_number: '', issue_place: 'Cục CSQLHC về TTXH', front_image_url: 'https://example.com/cccd-front.jpg' },
    { doc_type: 'CCCD_BACK', doc_number: '', issue_place: 'Cục CSQLHC về TTXH', back_image_url: 'https://example.com/cccd-back.jpg' },
  ]);

  // 3. Bank Accounts State
  const [bankAccounts, setBankAccounts] = useState<CustomerBankAccount[]>([
    { bank_code: 'TCB', bank_name: 'Techcombank', account_number: '', account_holder: '', bank_branch: 'Chi nhánh Hà Nội', is_default: true },
  ]);

  // 4. Authorized Persons State
  const [authPersons, setAuthPersons] = useState<AuthorizedPerson[]>([]);

  // 5. Services & Commodities State
  const [isOnlineTrading, setIsOnlineTrading] = useState(true);
  const [isCallTrading, setIsCallTrading] = useState(true);
  const [selectedCommodities, setSelectedCommodities] = useState<string[]>(['AGRI', 'METAL', 'ENERGY', 'RAW']);

  const handleAddBankAccount = () => {
    setBankAccounts([
      ...bankAccounts,
      { bank_code: 'VCB', bank_name: 'Vietcombank', account_number: '', account_holder: fullName.toUpperCase(), is_default: false },
    ]);
  };

  const handleAddAuthPerson = () => {
    setAuthPersons([
      ...authPersons,
      { full_name: '', id_number: '', id_type: 'CCCD', relationship: 'Ủy quyền giao dịch', authorization_scope: 'Toàn phần' },
    ]);
  };

  const handleSubmit = (e: React.FormEvent) => {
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

    setIsSubmitting(true);
    setTimeout(() => {
      setIsSubmitting(false);
      setSuccessMessage('Tạo mới hồ sơ khách hàng thành công! Trạng thái hồ sơ: CHỜ DUYỆT KYC (Maker-Checker).');
      setTimeout(() => {
        router.push('/backoffice/customers');
      }, 1500);
    }, 800);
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
          onClick={() => setActiveTab('AUTH')}
          className={`px-4 py-2.5 text-sm font-semibold rounded-t-lg transition-colors ${
            activeTab === 'AUTH'
              ? 'bo-tab active'
              : 'bo-tab'
          }`}
        >
          4. Người Ủy quyền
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
          5. Đăng ký Dịch vụ & Mặt hàng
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
                  <label className="bo-label">Mã Ngân Hàng</label>
                  <input
                    type="text"
                    value={b.bank_code}
                    onChange={(e) => {
                      const updated = [...bankAccounts];
                      updated[idx].bank_code = e.target.value;
                      setBankAccounts(updated);
                    }}
                    className="bo-field"
                  />
                </div>
                <div>
                  <label className="bo-label">Tên Ngân Hàng</label>
                  <input
                    type="text"
                    value={b.bank_name}
                    onChange={(e) => {
                      const updated = [...bankAccounts];
                      updated[idx].bank_name = e.target.value;
                      setBankAccounts(updated);
                    }}
                    className="bo-field"
                  />
                </div>
                <div>
                  <label className="bo-label">Số Tài Khoản</label>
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
              </div>
            ))}
          </div>
        )}

        {/* Tab 4: Authorized Persons */}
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
              <div className="bo-grid4">
                {[
                  { code: 'AGRI', name: 'Nông Sản (Ngô, Đậu Tương...)' },
                  { code: 'METAL', name: 'Kim Loại (Đồng, Bạc, Nhôm...)' },
                  { code: 'ENERGY', name: 'Năng Lượng (Dầu Thô, Khí...)' },
                  { code: 'RAW', name: 'Nguyên Liệu (Cà Phê, Đường...)' },
                ].map((item) => (
                  <label key={item.code} className="bo-option-card">
                    <input
                      type="checkbox"
                      checked={selectedCommodities.includes(item.code)}
                      onChange={(e) => {
                        if (e.target.checked) {
                          setSelectedCommodities([...selectedCommodities, item.code]);
                        } else {
                          setSelectedCommodities(selectedCommodities.filter((c) => c !== item.code));
                        }
                      }}
                      className="bo-check"
                    />
                    <span className="bo-sub-sm">{item.name}</span>
                  </label>
                ))}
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
