const SINGLE_SURNAMES = [
  "王", "李", "张", "刘", "陈", "杨", "黄", "赵", "吴", "周",
  "徐", "孙", "马", "朱", "胡", "郭", "何", "林", "高", "罗",
  "郑", "梁", "谢", "宋", "唐", "许", "韩", "冯", "邓", "曹",
  "彭", "曾", "萧", "田", "董", "袁", "潘", "于", "蒋", "蔡",
  "余", "杜", "叶", "程", "苏", "魏", "吕", "丁", "任", "沈",
  "姚", "卢", "姜", "崔", "钟", "谭", "陆", "汪", "范", "金",
  "石", "廖", "贾", "夏", "韦", "付", "方", "白", "邹", "孟",
  "熊", "秦", "邱", "江", "尹", "薛", "闫", "段", "雷", "侯",
  "龙", "史", "陶", "黎", "贺", "顾", "毛", "郝", "龚", "邵",
  "万", "钱", "严", "覃", "武", "戴", "莫", "孔", "向", "汤",
];

const COMPOUND_SURNAMES = [
  "欧阳", "司马", "上官", "诸葛", "夏侯", "东方", "皇甫", "慕容", "宇文", "司徒",
  "司空", "令狐", "南宫", "独孤", "公孙", "长孙", "轩辕", "百里", "端木", "尉迟",
  "闻人", "赫连", "澹台", "宗政", "濮阳", "公羊", "太史", "申屠", "仲孙", "钟离",
];

const GIVEN_NAME_CHARS = [
  "伟", "芳", "娜", "敏", "静", "丽", "强", "磊", "军", "洋",
  "勇", "艳", "杰", "娟", "涛", "明", "超", "秀", "霞", "平",
  "刚", "桂", "英", "华", "玉", "萍", "红", "玲", "飞", "宇",
  "浩", "然", "子", "轩", "梓", "涵", "诗", "琪", "思", "远",
  "文", "博", "哲", "天", "佑", "晨", "曦", "嘉", "怡", "欣",
  "悦", "雨", "泽", "俊", "豪", "建", "国", "志", "宏", "瑞",
  "雪", "梅", "兰", "竹", "松", "林", "森", "海", "江", "河",
  "山", "峰", "川", "云", "风", "星", "辰", "月", "阳", "辉",
  "光", "亮", "清", "雅", "婷", "慧", "琳", "洁", "莹", "颖",
  "佳", "梦", "瑶", "可", "馨", "若", "溪", "安", "康", "宁",
  "乐", "言", "诺", "诚", "信", "德", "凯", "翔", "航", "睿",
];

const EMAIL_PREFIXES = [
  "alice.chen",
  "bob.wang",
  "charlie.li",
  "diana.zhang",
  "evan.liu",
  "fiona.wu",
  "grace.zhou",
  "henry.zhao",
];

// 31 个省级行政区划代码（不含港澳台及国外），参考 Gist: win7killer/e658d5b54e23f5f1c123
const PROVINCE_CODES = [
  11, 12, 13, 14, 15,
  21, 22, 23,
  31, 32, 33, 34, 35, 36, 37,
  41, 42, 43, 44, 45, 46,
  50, 51, 52, 53, 54,
  61, 62, 63, 64, 65,
];

const CITY_DISTRICT_CODES = ["0101", "0201"];
const ID_WEIGHTS = [7, 9, 10, 5, 8, 4, 2, 1, 6, 3, 7, 9, 10, 5, 8, 4, 2];
const ID_CHECK_CODES = ["1", "0", "X", "9", "8", "7", "6", "5", "4", "3", "2"];

function randomInt(min: number, max: number): number {
  return Math.floor(Math.random() * (max - min + 1)) + min;
}

function pickRandom<T>(items: readonly T[]): T {
  return items[Math.floor(Math.random() * items.length)];
}

/**
 * 生成 2-4 个汉字的常见中文姓名：
 * 约 90% 为单姓 + 1~2 字名（2-3字），约 10% 为复姓 + 1~2 字名（3-4字）。
 */
export function generateChineseName(): string {
  const useCompound = Math.random() < 0.1;
  const surname = useCompound
    ? pickRandom(COMPOUND_SURNAMES)
    : pickRandom(SINGLE_SURNAMES);
  const givenLen = randomInt(1, 2);
  let givenName = "";
  for (let i = 0; i < givenLen; i++) {
    givenName += pickRandom(GIVEN_NAME_CHARS);
  }
  return surname + givenName;
}

/**
 * 生成符合 `/^1[3-9]\d{9}$/` 的中国大陆手机号。
 */
export function generatePhoneNumber(): string {
  const secondDigit = randomInt(3, 9);
  let rest = "";
  for (let i = 0; i < 9; i++) {
    rest += String(randomInt(0, 9));
  }
  return `1${secondDigit}${rest}`;
}

/**
 * 生成符合 GB 11643-1999 校验规则的 18 位中国居民身份证号：
 * 省市代码 + 18~50 岁随机生日 + 3 位顺序码 + 计算出的第 18 位校验码（支持 X）。
 */
export function generateIdCard(): string {
  const province = String(pickRandom(PROVINCE_CODES));
  const cityDistrict = pickRandom(CITY_DISTRICT_CODES);

  const now = Date.now();
  const msPerYear = 365 * 24 * 60 * 60 * 1000;
  const birthTime = randomInt(now - 50 * msPerYear, now - 18 * msPerYear);
  const birthDate = new Date(birthTime);
  const year = String(birthDate.getFullYear());
  const month = String(birthDate.getMonth() + 1).padStart(2, "0");
  const day = String(birthDate.getDate()).padStart(2, "0");

  const sequence = String(randomInt(0, 999)).padStart(3, "0");
  const body17 = `${province}${cityDistrict}${year}${month}${day}${sequence}`;

  let sum = 0;
  for (let i = 0; i < 17; i++) {
    sum += Number(body17[i]) * ID_WEIGHTS[i];
  }
  const checkCode = ID_CHECK_CODES[sum % 11];
  return `${body17}${checkCode}`;
}

export function generateEmail(idx: number): string {
  return `${EMAIL_PREFIXES[idx % EMAIL_PREFIXES.length]}@example.com`;
}
