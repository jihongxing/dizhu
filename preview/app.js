const categoryData = [
  {
    id: "eat",
    label: "吃",
    subtitle: "餐饮",
    kicker: "先从去哪吃切入",
    mapTitle: "把评分退场，把真实到场放回地图中央",
    sheetTitle: "今晚去哪吃",
    templateTitle: "场 / 物 / 人",
    proSummary: "用最克制的主页表达营业状态、主推信息和私域入口，不碰用户共识定义权。",
    places: [
      {
        id: "bridge-coffee",
        name: "桥下咖啡",
        district: "静安",
        distanceKm: 0.4,
        verified: true,
        bestFor: ["适合独处", "安静"],
        times: ["下午", "现在"],
        searchTerms: ["咖啡", "手冲", "窗边", "久坐", "静安"],
        score: 92,
        scoreLabel: "共识热",
        visitHeat: 86,
        debateValue: 9,
        pinType: "primary",
        pinPosition: { left: "42%", top: "38%" },
        image: "https://images.unsplash.com/photo-1501339847302-ac426a4a7cbb?auto=format&fit=crop&w=1200&q=80",
        listNote: "窗边位和手冲都稳，真正迷人的是四点以后那种慢下来。",
        guide: "午后四点以后最好，前排靠窗位比手冲更值得抢。",
        owner: "周三下午",
        ownerInitial: "周",
        ownerNote: "连续 12 次到场附和，当前定义权最高",
        visitCount: "438",
        debateRate: "9%",
        bestTime: "16:30",
        proHighlight: "冰滴拼巴斯克",
        proQuote: "四点以后再来，整家店才醒。",
        proTags: "#窗边久坐 #手冲极稳 #不催人",
        tags: [
          { title: "场", count: "18", items: ["#窗边久坐", "#木色偏暖", "#桌距舒服"] },
          { title: "物", count: "14", items: ["#手冲极稳", "#巴斯克偏轻", "#冰滴值得等"] },
          { title: "人", count: "9", items: ["#不催人", "#老板话少", "#适合一个人"] }
        ]
      },
      {
        id: "night-noodle",
        name: "长桥夜面",
        district: "徐汇",
        distanceKm: 1.8,
        verified: true,
        bestFor: ["夜里更对", "带朋友"],
        times: ["夜里", "现在"],
        searchTerms: ["面", "夜宵", "汤头", "徐汇", "夜里"],
        score: 87,
        scoreLabel: "夜场稳",
        visitHeat: 91,
        debateValue: 7,
        pinType: "secondary",
        pinPosition: { left: "66%", top: "54%" },
        image: "https://images.unsplash.com/photo-1526318896980-cf78c088247c?auto=format&fit=crop&w=1200&q=80",
        listNote: "汤头干净，十一点以后气氛最好，别穿太讲究。",
        guide: "别七点去挤，十点半以后才是它真正的表情。",
        owner: "阿炳不加香菜",
        ownerInitial: "阿",
        ownerNote: "夜场到店记录高，异议率长期维持低位",
        visitCount: "302",
        debateRate: "7%",
        bestTime: "22:40",
        proHighlight: "葱油拌面 + 卤蛋",
        proQuote: "真正的那口气，要等街边安静一点才出来。",
        proTags: "#夜里更对 #汤头干净 #老板脾气直",
        tags: [
          { title: "场", count: "12", items: ["#夜里更对", "#桌椅旧", "#热气很足"] },
          { title: "物", count: "19", items: ["#汤头干净", "#葱油香", "#卤蛋要加"] },
          { title: "人", count: "11", items: ["#老板脾气直", "#翻台快", "#不适合聊天"] }
        ]
      },
      {
        id: "roof-bar",
        name: "梧桐屋顶酒馆",
        district: "长宁",
        distanceKm: 2.7,
        verified: false,
        bestFor: ["带朋友", "出片"],
        times: ["夜里", "周末"],
        searchTerms: ["屋顶", "酒馆", "落日", "长宁", "约会"],
        score: 81,
        scoreLabel: "景观点",
        visitHeat: 72,
        debateValue: 14,
        pinType: "muted",
        pinPosition: { left: "28%", top: "61%" },
        image: "https://images.unsplash.com/photo-1514933651103-005eec06c04b?auto=format&fit=crop&w=1200&q=80",
        listNote: "不是为了酒单，是为了风和城市边缘感。",
        guide: "六点半前占边位，天黑后一切都会拥挤起来。",
        owner: "偏南风",
        ownerInitial: "偏",
        ownerNote: "场景感标签稳定领先，争议主要来自噪音时段",
        visitCount: "196",
        debateRate: "14%",
        bestTime: "18:20",
        proHighlight: "落日双人位",
        proQuote: "如果只点一杯，就把时间留给天色变化。",
        proTags: "#落日刚好 #风大 #酒单普通",
        tags: [
          { title: "场", count: "15", items: ["#落日刚好", "#风大", "#边位最好"] },
          { title: "物", count: "8", items: ["#酒单普通", "#轻食一般", "#只点经典"] },
          { title: "人", count: "7", items: ["#拍照客多", "#八点后吵", "#适合约会"] }
        ]
      }
    ]
  },
  {
    id: "play",
    label: "玩",
    subtitle: "街区",
    kicker: "地点从店扩到玩",
    mapTitle: "把展览、街区、公园和空间活动纳入同一张真实地图",
    sheetTitle: "这个周末去哪玩",
    templateTitle: "场 / 事 / 人",
    proSummary: "空间经营者只维护官方信息和活动节奏，地点气质仍由到场用户共同定义。",
    places: [
      {
        id: "market-yard",
        name: "旧厂周末市集",
        district: "普陀",
        distanceKm: 1.1,
        verified: true,
        bestFor: ["带朋友", "周末"],
        times: ["周末", "下午"],
        searchTerms: ["市集", "旧厂", "黑胶", "普陀"],
        score: 90,
        scoreLabel: "周末热",
        visitHeat: 88,
        debateValue: 8,
        pinType: "primary",
        pinPosition: { left: "58%", top: "42%" },
        image: "https://images.unsplash.com/photo-1529156069898-49953e39b3ac?auto=format&fit=crop&w=1200&q=80",
        listNote: "不是买东西，是去感受人和摊位之间那种松弛密度。",
        guide: "两点前到最舒服，四点后会从逛变成挤。",
        owner: "老仓库门口",
        ownerInitial: "仓",
        ownerNote: "对活动节奏和人群密度判断最稳定",
        visitCount: "512",
        debateRate: "8%",
        bestTime: "13:40",
        proHighlight: "本周黑胶摊主联名",
        proQuote: "别冲最热闹的那排，角落摊位更有意思。",
        proTags: "#逛感很好 #四点后拥挤 #角落摊更妙",
        tags: [
          { title: "场", count: "16", items: ["#老厂房感", "#动线松", "#树荫多"] },
          { title: "事", count: "13", items: ["#角落摊更妙", "#黑胶值得停", "#咖啡排队长"] },
          { title: "人", count: "9", items: ["#情侣多", "#穿搭密度高", "#适合带朋友"] }
        ]
      },
      {
        id: "book-space",
        name: "梧桐旧书空间",
        district: "静安",
        distanceKm: 0.9,
        verified: true,
        bestFor: ["适合独处", "安静"],
        times: ["下午", "周末"],
        searchTerms: ["书店", "旧书", "独立出版", "静安"],
        score: 84,
        scoreLabel: "静态好",
        visitHeat: 77,
        debateValue: 6,
        pinType: "secondary",
        pinPosition: { left: "31%", top: "55%" },
        image: "https://images.unsplash.com/photo-1507842217343-583bb7270b66?auto=format&fit=crop&w=1200&q=80",
        listNote: "更像一个能久待的空间，不是靠打卡强撑出来的书店。",
        guide: "工作日下午比周末更像它本来的样子。",
        owner: "在角落翻册子",
        ownerInitial: "翻",
        ownerNote: "静态场景与停留体验的附和率高",
        visitCount: "266",
        debateRate: "6%",
        bestTime: "15:10",
        proHighlight: "独立出版角",
        proQuote: "别急着拍，先在二楼坐一会儿。",
        proTags: "#二楼更好 #适合慢逛 #店员不打扰",
        tags: [
          { title: "场", count: "12", items: ["#二楼更好", "#木味重", "#采光柔"] },
          { title: "事", count: "10", items: ["#独立出版多", "#适合慢逛", "#活动少而精"] },
          { title: "人", count: "7", items: ["#店员不打扰", "#情侣少", "#适合一个人"] }
        ]
      },
      {
        id: "city-park",
        name: "愚园口袋公园",
        district: "长宁",
        distanceKm: 2.2,
        verified: false,
        bestFor: ["适合独处", "安静"],
        times: ["现在", "周末"],
        searchTerms: ["公园", "放映", "树荫", "长宁"],
        score: 78,
        scoreLabel: "放松点",
        visitHeat: 66,
        debateValue: 11,
        pinType: "muted",
        pinPosition: { left: "72%", top: "60%" },
        image: "https://images.unsplash.com/photo-1506744038136-46273834b3fb?auto=format&fit=crop&w=1200&q=80",
        listNote: "不是景点，但在对的时候会突然很好。",
        guide: "早上十点前有风，午后就更适合带饮料坐着。",
        owner: "慢慢坐着的人",
        ownerInitial: "慢",
        ownerNote: "对时段和噪音波动的描述最有代表性",
        visitCount: "198",
        debateRate: "11%",
        bestTime: "09:50",
        proHighlight: "周六草地放映",
        proQuote: "不是每次都好，但好起来的时候很真。",
        proTags: "#上午更舒服 #树荫够 #不必专程来",
        tags: [
          { title: "场", count: "11", items: ["#树荫够", "#草地平", "#座位有限"] },
          { title: "事", count: "9", items: ["#适合坐着发呆", "#周六有放映", "#不用打卡"] },
          { title: "人", count: "6", items: ["#遛狗多", "#亲子偶有", "#工作日更静"] }
        ]
      }
    ]
  },
  {
    id: "shoot",
    label: "拍",
    subtitle: "机位",
    kicker: "地点可以是机位",
    mapTitle: "把街景、屋顶、光影点和特别视角当作可定义的地点",
    sheetTitle: "今天去哪拍",
    templateTitle: "景 / 光 / 人流",
    proSummary: "对于摄影空间和场地方，Pro 更多是补齐开放时间、预约须知和现场提醒。",
    places: [
      {
        id: "roof-shot",
        name: "长乐路天台机位",
        district: "静安",
        distanceKm: 1.6,
        verified: true,
        bestFor: ["出片", "带朋友"],
        times: ["下午", "夜里"],
        searchTerms: ["天台", "逆光", "机位", "静安"],
        score: 93,
        scoreLabel: "出片稳",
        visitHeat: 84,
        debateValue: 5,
        pinType: "primary",
        pinPosition: { left: "54%", top: "34%" },
        image: "https://images.unsplash.com/photo-1494526585095-c41746248156?auto=format&fit=crop&w=1200&q=80",
        listNote: "真正值钱的是傍晚逆光和楼线，不是天台本身。",
        guide: "日落前 25 分钟站西侧，城市层次会自己出来。",
        owner: "逆光的人",
        ownerInitial: "逆",
        ownerNote: "对出片窗口判断最稳定，附和权重持续领先",
        visitCount: "376",
        debateRate: "5%",
        bestTime: "18:05",
        proHighlight: "日落拍摄提醒",
        proQuote: "别急着按快门，先等那条楼线被光切开。",
        proTags: "#逆光最强 #六点窗口 #不适合阴天",
        tags: [
          { title: "景", count: "14", items: ["#楼线层次好", "#城市边缘感", "#广角更稳"] },
          { title: "光", count: "17", items: ["#逆光最强", "#六点窗口", "#阴天不值"] },
          { title: "人流", count: "8", items: ["#周末有人", "#需要排位", "#工作日轻松"] }
        ]
      },
      {
        id: "alley-shot",
        name: "武康路转角影口",
        district: "徐汇",
        distanceKm: 1.2,
        verified: true,
        bestFor: ["出片", "适合独处"],
        times: ["现在", "下午"],
        searchTerms: ["武康路", "胶片", "街景", "徐汇"],
        score: 85,
        scoreLabel: "街景感",
        visitHeat: 71,
        debateValue: 10,
        pinType: "secondary",
        pinPosition: { left: "28%", top: "59%" },
        image: "https://images.unsplash.com/photo-1514565131-fce0801e5785?auto=format&fit=crop&w=1200&q=80",
        listNote: "不是宏大场景，是线条和行人偶然撞在一起的那一秒。",
        guide: "阴天更高级，晴天反而容易变俗。",
        owner: "站路口的人",
        ownerInitial: "路",
        ownerNote: "对天气与风格关系的描述最具代表性",
        visitCount: "244",
        debateRate: "10%",
        bestTime: "14:20",
        proHighlight: "街区导览路线",
        proQuote: "靠运气，但好天气未必是好答案。",
        proTags: "#阴天更好 #人流不稳 #适合胶片",
        tags: [
          { title: "景", count: "13", items: ["#线条干净", "#梧桐压顶", "#街景层次足"] },
          { title: "光", count: "12", items: ["#阴天更好", "#中午太硬", "#雨后有反光"] },
          { title: "人流", count: "10", items: ["#人流不稳", "#周末车多", "#早晨好拍"] }
        ]
      },
      {
        id: "gallery-light",
        name: "白盒展厅窗边",
        district: "普陀",
        distanceKm: 3.4,
        verified: false,
        bestFor: ["出片", "安静"],
        times: ["下午", "周末"],
        searchTerms: ["展厅", "窗边", "侧光", "普陀"],
        score: 79,
        scoreLabel: "室内稳",
        visitHeat: 62,
        debateValue: 12,
        pinType: "muted",
        pinPosition: { left: "70%", top: "55%" },
        image: "https://images.unsplash.com/photo-1500530855697-b586d89ba3ee?auto=format&fit=crop&w=1200&q=80",
        listNote: "不靠陈列，靠侧面那束稳定的光。",
        guide: "下午三点前最好，之后对比度会明显掉下来。",
        owner: "窗边站位派",
        ownerInitial: "窗",
        ownerNote: "对室内光线变化的描述附和率最高",
        visitCount: "168",
        debateRate: "12%",
        bestTime: "14:45",
        proHighlight: "展览档期同步",
        proQuote: "真正有用的是那束光，不是展墙文案。",
        proTags: "#侧光稳 #三点前去 #背景很干净",
        tags: [
          { title: "景", count: "9", items: ["#背景很干净", "#空间留白多", "#适合半身"] },
          { title: "光", count: "14", items: ["#侧光稳", "#三点前去", "#阴天也能拍"] },
          { title: "人流", count: "6", items: ["#平日更空", "#周末排人", "#拍摄效率一般"] }
        ]
      }
    ]
  },
  {
    id: "rest",
    label: "躺",
    subtitle: "放空",
    kicker: "地点也可以是发呆的地方",
    mapTitle: "把适合独处、放空、停留的地点纳入真实共识层",
    sheetTitle: "今天去哪躺",
    templateTitle: "场 / 噪音 / 停留感",
    proSummary: "对安静空间经营者来说，最有价值的是说明状态和边界，不是过度包装。",
    places: [
      {
        id: "river-bank",
        name: "苏河湾台阶",
        district: "静安",
        distanceKm: 0.7,
        verified: true,
        bestFor: ["适合独处", "安静"],
        times: ["现在", "下午"],
        searchTerms: ["台阶", "河边", "发呆", "静安"],
        score: 89,
        scoreLabel: "发呆点",
        visitHeat: 82,
        debateValue: 8,
        pinType: "primary",
        pinPosition: { left: "50%", top: "40%" },
        image: "https://images.unsplash.com/photo-1507525428034-b723cf961d3e?auto=format&fit=crop&w=1200&q=80",
        listNote: "不需要节目，能安静坐二十分钟就成立。",
        guide: "傍晚风最大，坐靠内侧一格会更舒服。",
        owner: "带耳机的人",
        ownerInitial: "耳",
        ownerNote: "停留感判断稳定，异议主要来自晚高峰噪音",
        visitCount: "287",
        debateRate: "8%",
        bestTime: "17:40",
        proHighlight: "周边洗手间指引",
        proQuote: "别追求最前排，靠后一点反而更松。",
        proTags: "#风舒服 #晚高峰吵 #适合独处",
        tags: [
          { title: "场", count: "12", items: ["#台阶舒服", "#视野开", "#不必专程"] },
          { title: "噪音", count: "10", items: ["#晚高峰吵", "#风声盖过车声", "#周末更松"] },
          { title: "停留感", count: "15", items: ["#适合独处", "#坐二十分钟刚好", "#不需要消费"] }
        ]
      },
      {
        id: "quiet-lobby",
        name: "旧楼中庭长椅",
        district: "黄浦",
        distanceKm: 1.5,
        verified: true,
        bestFor: ["安静", "适合独处"],
        times: ["下午", "现在"],
        searchTerms: ["长椅", "中庭", "回血", "黄浦"],
        score: 83,
        scoreLabel: "低压点",
        visitHeat: 70,
        debateValue: 7,
        pinType: "secondary",
        pinPosition: { left: "27%", top: "58%" },
        image: "https://images.unsplash.com/photo-1494526585095-c41746248156?auto=format&fit=crop&w=1200&q=80",
        listNote: "冷气、长椅和很低的人声，足够支撑一段小空白。",
        guide: "工作日下午三点最稳，别在饭点前后去。",
        owner: "把手机扣下的人",
        ownerInitial: "扣",
        ownerNote: "对噪音波动与停留长度描述最稳定",
        visitCount: "174",
        debateRate: "7%",
        bestTime: "15:00",
        proHighlight: "静音时段提醒",
        proQuote: "不是好看，是很有用的安静。",
        proTags: "#冷气足 #人声低 #适合回血",
        tags: [
          { title: "场", count: "9", items: ["#阴凉", "#长椅深", "#空间不压迫"] },
          { title: "噪音", count: "11", items: ["#人声低", "#饭点会乱", "#空调声稳定"] },
          { title: "停留感", count: "13", items: ["#适合回血", "#坐半小时没压力", "#不被打扰"] }
        ]
      },
      {
        id: "campus-lawn",
        name: "梧桐草坡边",
        district: "长宁",
        distanceKm: 2.9,
        verified: false,
        bestFor: ["安静", "周末"],
        times: ["周末", "下午"],
        searchTerms: ["草坡", "树影", "天气", "长宁"],
        score: 77,
        scoreLabel: "天气型",
        visitHeat: 58,
        debateValue: 15,
        pinType: "muted",
        pinPosition: { left: "71%", top: "62%" },
        image: "https://images.unsplash.com/photo-1470115636492-6d2b56f9146d?auto=format&fit=crop&w=1200&q=80",
        listNote: "很吃天气，但天气一对，就会突然拥有完整下午。",
        guide: "带水，带垫子，别带太多安排。",
        owner: "躺着看树梢",
        ownerInitial: "树",
        ownerNote: "受天气影响大，但高分时的附和强度很高",
        visitCount: "138",
        debateRate: "15%",
        bestTime: "16:20",
        proHighlight: "草地开放状态",
        proQuote: "它不是一直成立，但成立的时候会很完整。",
        proTags: "#很看天气 #树影好 #不要专门来拍照",
        tags: [
          { title: "场", count: "10", items: ["#树影好", "#坡度缓", "#地面干净"] },
          { title: "噪音", count: "8", items: ["#工作日低", "#周末孩子多", "#风大时好"] },
          { title: "停留感", count: "12", items: ["#很看天气", "#适合躺着", "#不要赶时间"] }
        ]
      }
    ]
  }
];

const mapStates = [
  {
    id: "consensus",
    label: "共识热度",
    subtitle: "值不值得去",
    kicker: "当前地图状态",
    note: "默认看共识值，帮助用户先判断值不值得去。",
    legendLeft: "当前共识值",
    legendRight: "当前选中地点",
    metricKey: "score",
    metricFormat: (place) => `${place.score} 共识`
  },
  {
    id: "visit",
    label: "到场密度",
    subtitle: "有没有人在去",
    kicker: "当前地图状态",
    note: "看最近真实到场附和的密度，帮助判断是不是正在发生。",
    legendLeft: "到场热度",
    legendRight: "当前位置附近",
    metricKey: "visitHeat",
    metricFormat: (place) => `${place.visitHeat} 到场`
  },
  {
    id: "debate",
    label: "争议波动",
    subtitle: "意见稳不稳",
    kicker: "当前地图状态",
    note: "争议高不一定差，但代表这个地点更看时段、天气和人群。",
    legendLeft: "争议强度",
    legendRight: "当前选中地点",
    metricKey: "debateValue",
    metricFormat: (place) => `${place.debateValue}% 异议`
  }
];

const quickFilters = [
  { id: "quiet", label: "安静", mood: "安静" },
  { id: "solo", label: "适合独处", mood: "适合独处" },
  { id: "night", label: "夜里更对", mood: "夜里更对" },
  { id: "photo", label: "出片", mood: "出片" }
];

const filterOptions = {
  distance: [
    { id: "any", label: "不限" },
    { id: "1", label: "1km 内" },
    { id: "2", label: "2km 内" },
    { id: "3", label: "3km 内" }
  ],
  time: [
    { id: "any", label: "不限" },
    { id: "now", label: "现在" },
    { id: "afternoon", label: "下午" },
    { id: "night", label: "夜里" },
    { id: "weekend", label: "周末" }
  ],
  mood: [
    { id: "any", label: "不限" },
    { id: "quiet", label: "安静" },
    { id: "solo", label: "适合独处" },
    { id: "friends", label: "带朋友" },
    { id: "photo", label: "出片" }
  ],
  sort: [
    { id: "consensus", label: "共识值" },
    { id: "distance", label: "离我最近" },
    { id: "visit", label: "到场热度" },
    { id: "debate", label: "争议最低" }
  ]
};

const state = {
  activeCategoryId: categoryData[0].id,
  activePlaceId: categoryData[0].places[0].id,
  activeMapStateId: mapStates[0].id,
  searchQuery: "",
  filters: {
    verifiedOnly: false,
    distance: "any",
    time: "any",
    mood: "any",
    sort: "consensus"
  },
  quickFilterId: "",
  overlays: {
    filter: false,
    verify: false
  },
  verification: {
    status: "idle",
    verifiedPlaceId: "",
    message: "到场后可解锁附和、异议、新标签与申请篡位。"
  }
};

const refs = {
  categoryStrip: document.getElementById("category-strip"),
  mapStateStrip: document.getElementById("map-state-strip"),
  quickFilterStrip: document.getElementById("quick-filter-strip"),
  placeList: document.getElementById("place-list"),
  mapPins: document.getElementById("map-pins"),
  categoryKicker: document.getElementById("category-kicker"),
  mapTitle: document.getElementById("map-title"),
  mapStateKicker: document.getElementById("map-state-kicker"),
  mapStateName: document.getElementById("map-state-name"),
  mapStateNote: document.getElementById("map-state-note"),
  legendLeft: document.getElementById("legend-left"),
  legendRight: document.getElementById("legend-right"),
  sheetTitle: document.getElementById("sheet-title"),
  resultCountChip: document.getElementById("result-count-chip"),
  resultSummary: document.getElementById("result-summary"),
  searchScope: document.getElementById("search-scope"),
  searchInput: document.getElementById("search-input"),
  clearSearch: document.getElementById("clear-search"),
  emptyState: document.getElementById("empty-state"),
  detailHero: document.getElementById("detail-hero"),
  detailCategory: document.getElementById("detail-category"),
  detailName: document.getElementById("detail-name"),
  detailGuide: document.getElementById("detail-guide"),
  ownerAvatar: document.getElementById("owner-avatar"),
  ownerName: document.getElementById("owner-name"),
  ownerNote: document.getElementById("owner-note"),
  consensusScore: document.getElementById("consensus-score"),
  tagTemplateTitle: document.getElementById("tag-template-title"),
  tagColumns: document.getElementById("tag-columns"),
  visitCount: document.getElementById("visit-count"),
  debateRate: document.getElementById("debate-rate"),
  bestTime: document.getElementById("best-time"),
  proPlaceName: document.getElementById("pro-place-name"),
  proSummary: document.getElementById("pro-summary"),
  proHighlight: document.getElementById("pro-highlight"),
  proOwnerName: document.getElementById("pro-owner-name"),
  proTags: document.getElementById("pro-tags"),
  proQuote: document.getElementById("pro-quote"),
  filterOverlay: document.getElementById("filter-overlay"),
  verifyOverlay: document.getElementById("verify-overlay"),
  verifiedToggle: document.getElementById("verified-toggle"),
  distanceOptions: document.getElementById("distance-options"),
  timeOptions: document.getElementById("time-options"),
  moodOptions: document.getElementById("mood-options"),
  sortOptions: document.getElementById("sort-options"),
  applyFilters: document.getElementById("apply-filters"),
  resetFilters: document.getElementById("reset-filters"),
  openFilter: document.getElementById("open-filter"),
  openFilterInline: document.getElementById("open-filter-inline"),
  verifyTrigger: document.getElementById("verify-trigger"),
  verifyStatusPill: document.getElementById("verify-status-pill"),
  verifyTitle: document.getElementById("verify-title"),
  verifyPlaceName: document.getElementById("verify-place-name"),
  verifyCopy: document.getElementById("verify-copy"),
  verifyLog: document.getElementById("verify-log"),
  verifyResult: document.getElementById("verify-result"),
  verifyStart: document.getElementById("verify-start"),
  verifyPermissionDenied: document.getElementById("verify-permission-denied"),
  simulateFar: document.getElementById("simulate-far"),
  simulateRisk: document.getElementById("simulate-risk"),
  verifyActions: document.getElementById("verify-actions"),
  closeVerify: document.getElementById("close-verify"),
  detailVisitStatus: document.getElementById("detail-visit-status"),
  supportAction: document.getElementById("support-action"),
  disputeAction: document.getElementById("dispute-action"),
  tagAction: document.getElementById("tag-action")
};

function getActiveCategory() {
  return categoryData.find((category) => category.id === state.activeCategoryId) || categoryData[0];
}

function getActiveMapState() {
  return mapStates.find((item) => item.id === state.activeMapStateId) || mapStates[0];
}

function getAllPlacesForCategory() {
  return getActiveCategory().places;
}

function getFilteredPlaces() {
  const query = state.searchQuery.trim().toLowerCase();
  let places = getAllPlacesForCategory().filter((place) => {
    const pool = [
      place.name,
      place.district,
      place.listNote,
      place.guide,
      ...place.searchTerms,
      ...place.bestFor,
      ...place.tags.flatMap((group) => group.items)
    ].join(" ").toLowerCase();

    const searchPass = !query || pool.includes(query);
    const verifiedPass = !state.filters.verifiedOnly || place.verified;
    const distancePass =
      state.filters.distance === "any" ||
      place.distanceKm <= Number(state.filters.distance);
    const timePass =
      state.filters.time === "any" ||
      place.times.includes(
        {
          now: "现在",
          afternoon: "下午",
          night: "夜里",
          weekend: "周末"
        }[state.filters.time]
      );
    const moodPass =
      state.filters.mood === "any" ||
      place.bestFor.includes(
        {
          quiet: "安静",
          solo: "适合独处",
          friends: "带朋友",
          photo: "出片"
        }[state.filters.mood]
      );
    const quickPass =
      !state.quickFilterId ||
      place.bestFor.includes(
        quickFilters.find((item) => item.id === state.quickFilterId)?.mood || ""
      );

    return searchPass && verifiedPass && distancePass && timePass && moodPass && quickPass;
  });

  places = places.sort((a, b) => {
    switch (state.filters.sort) {
      case "distance":
        return a.distanceKm - b.distanceKm;
      case "visit":
        return b.visitHeat - a.visitHeat;
      case "debate":
        return a.debateValue - b.debateValue;
      case "consensus":
      default:
        return b.score - a.score;
    }
  });

  return places;
}

function getActivePlace() {
  const filtered = getFilteredPlaces();
  const matched = filtered.find((place) => place.id === state.activePlaceId);
  if (matched) {
    return matched;
  }
  const all = getAllPlacesForCategory();
  const fallback = filtered[0] || all[0];
  if (fallback) {
    state.activePlaceId = fallback.id;
  }
  return fallback;
}

function renderChoiceGroup(container, options, activeValue, onSelect) {
  container.innerHTML = "";
  options.forEach((option) => {
    const button = document.createElement("button");
    button.type = "button";
    button.className = `choice-chip${option.id === activeValue ? " is-active" : ""}`;
    button.textContent = option.label;
    button.addEventListener("click", () => onSelect(option.id));
    container.appendChild(button);
  });
}

function renderCategories() {
  refs.categoryStrip.innerHTML = "";
  categoryData.forEach((category) => {
    const button = document.createElement("button");
    button.type = "button";
    button.className = `category-chip${category.id === state.activeCategoryId ? " is-active" : ""}`;
    button.innerHTML = `<strong>${category.label}</strong><small>${category.subtitle}</small>`;
    button.addEventListener("click", () => {
      state.activeCategoryId = category.id;
      state.activePlaceId = category.places[0].id;
      state.searchQuery = "";
      refs.searchInput.value = "";
      state.quickFilterId = "";
      render();
    });
    refs.categoryStrip.appendChild(button);
  });
}

function renderMapStates() {
  refs.mapStateStrip.innerHTML = "";
  mapStates.forEach((item) => {
    const button = document.createElement("button");
    button.type = "button";
    button.className = `state-chip${item.id === state.activeMapStateId ? " is-active" : ""}`;
    button.innerHTML = `<strong>${item.label}</strong><small>${item.subtitle}</small>`;
    button.addEventListener("click", () => {
      state.activeMapStateId = item.id;
      render();
    });
    refs.mapStateStrip.appendChild(button);
  });
}

function renderQuickFilters() {
  refs.quickFilterStrip.innerHTML = "";
  quickFilters.forEach((item) => {
    const button = document.createElement("button");
    button.type = "button";
    button.className = `quick-filter-chip${item.id === state.quickFilterId ? " is-active" : ""}`;
    button.textContent = item.label;
    button.addEventListener("click", () => {
      state.quickFilterId = state.quickFilterId === item.id ? "" : item.id;
      render();
    });
    refs.quickFilterStrip.appendChild(button);
  });
}

function renderPlaceList() {
  const places = getFilteredPlaces();
  refs.placeList.innerHTML = "";
  refs.emptyState.hidden = places.length > 0;

  places.forEach((place) => {
    const card = document.createElement("button");
    card.type = "button";
    card.className = `place-card${place.id === state.activePlaceId ? " is-active" : ""}`;
    card.innerHTML = `
      <div class="place-thumb" style="background-image:url('${place.image}')"></div>
      <div class="place-copy">
        <h4>${place.name}</h4>
        <p class="place-subline">${place.district} · ${place.distanceKm.toFixed(1)} km · ${place.verified ? "已验证" : "未验证"}</p>
        <p>${place.listNote}</p>
        <div class="mini-tags">
          ${place.tags[0].items.slice(0, 2).map((item) => `<span>${item}</span>`).join("")}
        </div>
      </div>
      <div class="place-meta">
        <strong class="meta-score">${place.score}</strong>
        <span class="meta-label">${place.scoreLabel}</span>
        <span class="meta-distance">${place.bestFor[0]}</span>
      </div>
    `;
    card.addEventListener("click", () => {
      state.activePlaceId = place.id;
      render();
    });
    refs.placeList.appendChild(card);
  });
}

function renderMapPins() {
  const places = getFilteredPlaces();
  const activeMapState = getActiveMapState();
  refs.mapPins.innerHTML = "";
  places.forEach((place) => {
    const button = document.createElement("button");
    button.type = "button";
    const classNames = ["map-pin"];
    if (place.pinType === "secondary") classNames.push("is-secondary");
    if (place.pinType === "muted") classNames.push("is-muted");
    if (place.id === state.activePlaceId) classNames.push("is-active");
    button.className = classNames.join(" ");
    button.style.left = place.pinPosition.left;
    button.style.top = place.pinPosition.top;
    button.innerHTML = `
      <span class="pin-dot"></span>
      <span class="pin-label">${place.name}</span>
      <span class="pin-metric">${activeMapState.metricFormat(place)}</span>
    `;
    button.addEventListener("click", () => {
      state.activePlaceId = place.id;
      render();
    });
    refs.mapPins.appendChild(button);
  });
}

function renderMapMeta() {
  const category = getActiveCategory();
  const activeMapState = getActiveMapState();
  const places = getFilteredPlaces();

  refs.categoryKicker.textContent = category.kicker;
  refs.mapTitle.textContent = category.mapTitle;
  refs.mapStateKicker.textContent = activeMapState.kicker;
  refs.mapStateName.textContent = activeMapState.label;
  refs.mapStateNote.textContent = activeMapState.note;
  refs.legendLeft.innerHTML =
    `<i class="legend-dot ${activeMapState.id === "debate" ? "debate" : activeMapState.id === "visit" ? "visit" : "live"}"></i>${activeMapState.legendLeft}`;
  refs.legendRight.innerHTML = `<i class="legend-dot visit"></i>${activeMapState.legendRight}`;
  refs.sheetTitle.textContent = category.sheetTitle;
  refs.resultCountChip.textContent = `${places.length} 个地点`;
  refs.searchScope.textContent = `当前在 ${category.label} 分类内搜索`;

  const summaryParts = [];
  summaryParts.push(`按${filterOptions.sort.find((item) => item.id === state.filters.sort)?.label || "共识值"}排序`);
  if (state.filters.distance !== "any") summaryParts.push(`${state.filters.distance}km 内`);
  if (state.filters.time !== "any") summaryParts.push(filterOptions.time.find((item) => item.id === state.filters.time)?.label || "");
  if (state.filters.mood !== "any") summaryParts.push(filterOptions.mood.find((item) => item.id === state.filters.mood)?.label || "");
  if (state.quickFilterId) summaryParts.push(quickFilters.find((item) => item.id === state.quickFilterId)?.label || "");
  if (state.searchQuery.trim()) summaryParts.push(`搜索“${state.searchQuery.trim()}”`);
  refs.resultSummary.textContent = summaryParts.join(" · ");
}

function renderDetail() {
  const category = getActiveCategory();
  const place = getActivePlace();
  if (!place) return;

  refs.detailHero.style.backgroundImage = `url('${place.image}')`;
  refs.detailCategory.textContent = category.label;
  refs.detailName.textContent = place.name;
  refs.detailGuide.textContent = place.guide;
  refs.ownerAvatar.textContent = place.ownerInitial;
  refs.ownerName.textContent = place.owner;
  refs.ownerNote.textContent = place.ownerNote;
  refs.consensusScore.textContent = place.score;
  refs.tagTemplateTitle.textContent = category.templateTitle;
  refs.visitCount.textContent = place.visitCount;
  refs.debateRate.textContent = place.debateRate;
  refs.bestTime.textContent = place.bestTime;
  refs.proPlaceName.textContent = place.name;
  refs.proSummary.textContent = category.proSummary;
  refs.proHighlight.textContent = place.proHighlight;
  refs.proOwnerName.textContent = place.owner;
  refs.proTags.textContent = place.proTags;
  refs.proQuote.textContent = place.proQuote;

  refs.tagColumns.innerHTML = "";
  place.tags.forEach((group) => {
    const block = document.createElement("article");
    block.className = "tag-group";
    block.innerHTML = `
      <div class="tag-group-head">
        <strong>${group.title}</strong>
        <span class="section-kicker">${group.count} 条</span>
      </div>
      <div class="tag-wall">
        ${group.items.map((item) => `<span class="tag-pill">${item}</span>`).join("")}
      </div>
    `;
    refs.tagColumns.appendChild(block);
  });

  const isVerifiedHere = state.verification.verifiedPlaceId === place.id;
  refs.detailVisitStatus.textContent = isVerifiedHere
    ? "已到场，可完整附和、异议和创建新标签"
    : "未到场，只能远程附和";
  refs.supportAction.disabled = false;
  refs.disputeAction.disabled = !isVerifiedHere;
  refs.tagAction.disabled = !isVerifiedHere;
}

function renderFilters() {
  refs.verifiedToggle.setAttribute("aria-pressed", String(state.filters.verifiedOnly));
  renderChoiceGroup(refs.distanceOptions, filterOptions.distance, state.filters.distance, (id) => {
    state.filters.distance = id;
    renderFilters();
  });
  renderChoiceGroup(refs.timeOptions, filterOptions.time, state.filters.time, (id) => {
    state.filters.time = id;
    renderFilters();
  });
  renderChoiceGroup(refs.moodOptions, filterOptions.mood, state.filters.mood, (id) => {
    state.filters.mood = id;
    renderFilters();
  });
  renderChoiceGroup(refs.sortOptions, filterOptions.sort, state.filters.sort, (id) => {
    state.filters.sort = id;
    renderFilters();
  });
}

function renderVerification() {
  const place = getActivePlace();
  const status = state.verification.status;
  const verifiedHere = place && state.verification.verifiedPlaceId === place.id;

  refs.verifyStatusPill.className = "verify-status-pill";
  refs.verifyPlaceName.textContent = place ? place.name : "";
  refs.verifyTitle.textContent = verifiedHere ? "你已完成到场验证" : "验证你是否在现场";
  refs.verifyCopy.textContent = verifiedHere
    ? `你已进入 ${place.name} 的 50 米范围内，可进行完整附和、异议、新标签与申请篡位。`
    : "开启定位后，将校验设备时序、定位状态和你与地点的距离。";

  const logs = refs.verifyLog.querySelectorAll(".verify-log-item");
  const steps = refs.verifyOverlay.querySelectorAll(".progress-step");
  logs.forEach((item) => item.className = "verify-log-item is-pending");
  steps.forEach((item) => item.className = "progress-step");

  if (status === "idle") {
    logs[0].className = "verify-log-item is-active";
    steps[0].className = "progress-step is-active";
    state.verification.message = "到场后可解锁附和、异议、新标签与申请篡位。";
  } else if (status === "checking-1") {
    logs[0].className = "verify-log-item is-active";
    steps[0].className = "progress-step is-active";
    state.verification.message = "正在申请定位授权。";
  } else if (status === "checking-2") {
    logs[0].className = "verify-log-item is-done";
    logs[1].className = "verify-log-item is-active";
    steps[0].className = "progress-step is-done";
    steps[1].className = "progress-step is-active";
    state.verification.message = "定位授权通过，正在检查设备时序与异常定位风险。";
  } else if (status === "checking-3") {
    logs[0].className = "verify-log-item is-done";
    logs[1].className = "verify-log-item is-done";
    logs[2].className = "verify-log-item is-active";
    steps[0].className = "progress-step is-done";
    steps[1].className = "progress-step is-done";
    steps[2].className = "progress-step is-active";
    state.verification.message = "设备状态正常，正在判断你与地点的距离。";
  } else if (status === "success") {
    logs[0].className = "verify-log-item is-done";
    logs[1].className = "verify-log-item is-done";
    logs[2].className = "verify-log-item is-done";
    steps.forEach((item) => item.className = "progress-step is-done");
    state.verification.message = `验证通过，你已在 ${place.name} 50 米范围内。`;
  } else if (status === "permission") {
    logs[0].className = "verify-log-item is-fail";
    steps[0].className = "progress-step is-active";
    state.verification.message = "你拒绝了定位授权，因此仍只能远程附和。";
  } else if (status === "far") {
    logs[0].className = "verify-log-item is-done";
    logs[1].className = "verify-log-item is-done";
    logs[2].className = "verify-log-item is-fail";
    steps[0].className = "progress-step is-done";
    steps[1].className = "progress-step is-done";
    steps[2].className = "progress-step is-active";
    state.verification.message = "你当前不在地点 50 米范围内，只能进行远程附和。";
  } else if (status === "risk") {
    logs[0].className = "verify-log-item is-done";
    logs[1].className = "verify-log-item is-fail";
    steps[0].className = "progress-step is-done";
    steps[1].className = "progress-step is-active";
    state.verification.message = "检测到异常定位风险，本次验证未通过。";
  }

  refs.verifyResult.textContent = state.verification.message;
  refs.verifyResult.className = "verify-result";
  if (status === "success") refs.verifyResult.classList.add("is-success");
  if (["permission", "far", "risk"].includes(status)) refs.verifyResult.classList.add("is-fail");

  if (status === "success") {
    refs.verifyStatusPill.textContent = "已到场";
    refs.verifyStatusPill.classList.add("is-success");
  } else if (["permission", "far", "risk"].includes(status)) {
    refs.verifyStatusPill.textContent = "验证未通过";
    refs.verifyStatusPill.classList.add("is-fail");
  } else {
    refs.verifyStatusPill.textContent = verifiedHere ? "已到场" : "未到场";
    if (verifiedHere) refs.verifyStatusPill.classList.add("is-success");
  }

  if (status.startsWith("checking")) {
    refs.verifyStart.textContent = "校验中";
    refs.verifyStart.disabled = true;
    refs.verifyPermissionDenied.disabled = true;
    refs.simulateFar.disabled = true;
    refs.simulateRisk.disabled = true;
  } else if (status === "success") {
    refs.verifyStart.textContent = "完成";
    refs.verifyStart.disabled = false;
    refs.verifyPermissionDenied.disabled = true;
    refs.simulateFar.disabled = true;
    refs.simulateRisk.disabled = true;
  } else {
    refs.verifyStart.textContent = "授权并开始";
    refs.verifyStart.disabled = false;
    refs.verifyPermissionDenied.disabled = false;
    refs.simulateFar.disabled = false;
    refs.simulateRisk.disabled = false;
  }
}

function openOverlay(name) {
  state.overlays[name] = true;
  renderOverlays();
}

function closeOverlay(name) {
  state.overlays[name] = false;
  if (name === "verify" && state.verification.status !== "success") {
    state.verification.status = "idle";
  }
  renderOverlays();
}

function renderOverlays() {
  refs.filterOverlay.hidden = !state.overlays.filter;
  refs.verifyOverlay.hidden = !state.overlays.verify;
}

function resetFilters() {
  state.filters = {
    verifiedOnly: false,
    distance: "any",
    time: "any",
    mood: "any",
    sort: "consensus"
  };
  state.quickFilterId = "";
}

function runVerification(resultType = "success") {
  state.overlays.verify = true;
  renderOverlays();
  state.verification.status = "checking-1";
  renderVerification();

  setTimeout(() => {
    if (!state.overlays.verify) return;
    state.verification.status = "checking-2";
    renderVerification();
  }, 800);

  setTimeout(() => {
    if (!state.overlays.verify) return;
    state.verification.status = resultType === "risk" ? "risk" : "checking-3";
    renderVerification();
  }, 1600);

  setTimeout(() => {
    if (!state.overlays.verify) return;
    if (resultType === "success") {
      state.verification.status = "success";
      state.verification.verifiedPlaceId = state.activePlaceId;
    } else if (resultType === "far") {
      state.verification.status = "far";
    } else if (resultType === "risk") {
      state.verification.status = "risk";
    }
    render();
  }, 2500);
}

function bindEvents() {
  refs.searchInput.addEventListener("input", (event) => {
    state.searchQuery = event.target.value;
    render();
  });

  refs.clearSearch.addEventListener("click", () => {
    state.searchQuery = "";
    refs.searchInput.value = "";
    render();
  });

  refs.openFilter.addEventListener("click", () => openOverlay("filter"));
  refs.openFilterInline.addEventListener("click", () => openOverlay("filter"));
  refs.applyFilters.addEventListener("click", () => {
    closeOverlay("filter");
    render();
  });
  refs.resetFilters.addEventListener("click", () => {
    resetFilters();
    render();
  });
  refs.verifiedToggle.addEventListener("click", () => {
    state.filters.verifiedOnly = !state.filters.verifiedOnly;
    renderFilters();
  });

  document.querySelectorAll("[data-close='filter']").forEach((node) => {
    node.addEventListener("click", () => closeOverlay("filter"));
  });

  refs.verifyTrigger.addEventListener("click", () => {
    state.verification.status = "idle";
    openOverlay("verify");
    renderVerification();
  });

  refs.closeVerify.addEventListener("click", () => closeOverlay("verify"));
  refs.verifyPermissionDenied.addEventListener("click", () => {
    state.verification.status = "permission";
    render();
  });
  refs.verifyStart.addEventListener("click", () => {
    if (state.verification.status === "success") {
      closeOverlay("verify");
      render();
      return;
    }
    runVerification("success");
  });
  refs.simulateFar.addEventListener("click", () => runVerification("far"));
  refs.simulateRisk.addEventListener("click", () => runVerification("risk"));
}

function render() {
  renderCategories();
  renderMapStates();
  renderQuickFilters();
  renderPlaceList();
  renderMapPins();
  renderMapMeta();
  renderDetail();
  renderFilters();
  renderVerification();
  renderOverlays();
}

bindEvents();
render();
