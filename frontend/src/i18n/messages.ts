const zhCn = {
  common: {
    language: "语言",
    refresh: "刷新",
    retry: "重试",
    loading: "加载中...",
    empty: "还没有内容",
    unknown: "待补充",
    updatedAt: "更新时间",
    viewAll: "查看全部",
    verified: "已验证",
    open: "开放中",
    back: "返回",
    close: "关闭",
    share: "分享",
    searchAction: "搜索",
    manage: "管理",
    preferences: "偏好",
    privacySecurity: "隐私与安全",
    notifications: "通知",
    locationServices: "定位服务",
    proximityVerification: "到场验证",
    dataManagement: "数据管理",
    whileUsing: "使用时",
    trendingNow: "此刻热门",
    currentGuide: "当前指南",
    verifiedUsersHint: "验证用户获得更高信号权重"
  }
};

const enUs = {
  common: {
    language: "Language",
    refresh: "Refresh",
    retry: "Retry",
    loading: "Loading...",
    empty: "Nothing here yet",
    unknown: "Unknown",
    updatedAt: "Updated at",
    viewAll: "View all",
    verified: "Verified",
    open: "Open",
    back: "Back",
    close: "Close",
    share: "Share",
    searchAction: "Search",
    manage: "Manage",
    preferences: "Preferences",
    privacySecurity: "Privacy & Security",
    notifications: "Notifications",
    locationServices: "Location Services",
    proximityVerification: "Proximity Verification",
    dataManagement: "Data Management",
    whileUsing: "While Using",
    trendingNow: "Trending now",
    currentGuide: "Current guide",
    verifiedUsersHint: "Verified users gain higher signal weight"
  }
};

const jaJp = {
  common: {
    language: "言語",
    refresh: "更新",
    retry: "再試行",
    loading: "読み込み中...",
    empty: "まだ内容がありません",
    unknown: "未設定",
    updatedAt: "更新時刻",
    viewAll: "すべて見る",
    verified: "検証済み",
    open: "公開中",
    back: "戻る",
    close: "閉じる",
    share: "共有",
    searchAction: "検索",
    manage: "管理",
    preferences: "設定",
    privacySecurity: "プライバシーとセキュリティ",
    notifications: "通知",
    locationServices: "位置情報サービス",
    proximityVerification: "近接確認",
    dataManagement: "データ管理",
    whileUsing: "使用時",
    trendingNow: "今トレンド",
    currentGuide: "現在のガイド",
    verifiedUsersHint: "検証済みユーザーはより高いシグナル重みを得られます"
  }
};

const koKr = {
  common: {
    language: "언어",
    refresh: "새로고침",
    retry: "다시 시도",
    loading: "불러오는 중...",
    empty: "아직 내용이 없습니다",
    unknown: "미정",
    updatedAt: "업데이트 시각",
    viewAll: "전체 보기",
    verified: "검증됨",
    open: "공개중",
    back: "뒤로",
    close: "닫기",
    share: "공유",
    searchAction: "검색",
    manage: "관리",
    preferences: "환경설정",
    privacySecurity: "개인정보 및 보안",
    notifications: "알림",
    locationServices: "위치 서비스",
    proximityVerification: "근접 확인",
    dataManagement: "데이터 관리",
    whileUsing: "사용 중",
    trendingNow: "실시간 트렌드",
    currentGuide: "현재 가이드",
    verifiedUsersHint: "검증된 사용자는 더 높은 신호 가중치를 얻습니다"
  }
};

type MessageTree = {
  [key: string]: string | MessageTree;
};

export const messages: Record<string, MessageTree> = {
  "zh-CN": zhCn,
  "en-US": enUs,
  "ja-JP": jaJp,
  "ko-KR": koKr
};
