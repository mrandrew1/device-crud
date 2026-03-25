export type Device = {
  id: string;
  hostname: string;
  ip: string;
  location: string;
  is_active: boolean;
  created_at: string;
};

export type DevicePayload = {
  hostname: string;
  ip: string;
  location: string;
  is_active?: boolean;
};

export type DevicesQuery = {
  is_active?: boolean;
  search?: string;
};

