export interface UserProfile {
  userId: string;
  username: string; // Số tài khoản chứng khoán / GDCK
  fullName: string;
  email: string;
  phone: string;
  identityNo: string;
  isFirstLogin: boolean;
  twoFactorEnabled: boolean;
  twoFactorMethod: 'TOTP' | 'SMS' | 'PIN';
}

export interface SubAccountInfo {
  subAccountNo: string; // VD: 045C000123-1
  accountType: 'MARGIN' | 'NORMAL';
  status: 'ACTIVE' | 'LOCKED';
  currency: 'VND';
  isDefault: boolean;
}

export interface DeviceItem {
  deviceId: string;
  deviceName: string;
  browser: string;
  ipAddress: string;
  location: string;
  lastLoginTime: string;
  isCurrentDevice: boolean;
}
