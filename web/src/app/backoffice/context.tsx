'use client';

import React, { createContext, useContext, useState } from 'react';

type Role = 'ROLE_MAKER' | 'ROLE_CHECKER' | 'ROLE_ADMIN';

interface BackofficeContextType {
  currentRole: Role;
  setCurrentRole: (role: Role) => void;
  currentUserId: string;
  currentUserName: string;
}

const BackofficeContext = createContext<BackofficeContextType>({
  currentRole: 'ROLE_CHECKER',
  setCurrentRole: () => {},
  currentUserId: 'user-002',
  currentUserName: 'Nguyen Van Kiem',
});

export function useBackoffice() {
  return useContext(BackofficeContext);
}

export function BackofficeProvider({ children }: { children: React.ReactNode }) {
  const [currentRole, setCurrentRole] = useState<Role>('ROLE_CHECKER');

  return (
    <BackofficeContext.Provider value={{
      currentRole,
      setCurrentRole,
      currentUserId: 'user-002',
      currentUserName: 'Nguyen Van Kiem',
    }}>
      {children}
    </BackofficeContext.Provider>
  );
}
