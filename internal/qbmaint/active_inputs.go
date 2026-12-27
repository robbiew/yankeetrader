package qbmaint

// SHA-256 of original before worlds only. Multiple clocks may share one input.
var shipInputs = map[string]bool{
	"d41563313607474181eba8597fd0514f5508ecd5341450492ba8e8b8c6b05ea7": true, // kill-assets
	"ec00f49b436939bf7be10ccfb05fde822faf140f28e7930eb653ea9fcb4aaeb9": true, // kill-team-captain
	"2a3b3db9d2933501289871d4abf49e003105b40f388cfad4c5d139cdec3bd447": true, // weak-ship
	"ffa58f171db5efe4e325846346fa826daee4e35c0193a3ba666546ec9fd666ef": true, // strong-ship
	"7396fa274fb7f01ee9baf106dcf7336f5f15f06a7e021bdecdc561006e51e90b": true, // shields-only
	"9ba34280f47a8f16730b1f5a9bd100b8989a64ee8aceae36ed06cfd53b8a2b8a": true, // fighters-only
	"327c44a858a74b5d558d3e0ebaa293e1402ededd7ccb3bbbf775e63662d97a7c": true, // fighters-499
	"3e63bdd0ed34dff85d0762c6426c898fe13d2514cdab0ace64a495694d40091f": true, // fighters-500
	"e7ea5aed976ee53d1c81e9da989ca5b8cdf74ea399c65d6b41d811acd545e664": true, // fighters-5000
	"21986c11f2f51a8c7a8a418ce8b439d37c8a20f456aa991371fac074c46ca99a": true, // fighters-5001
	"01b320fff973f22124eb42e22d73f8f07e09a8305d26a4f617aa1d4b0a8f2272": true, // shields-499
	"38b70f115a3ad05ab02f2125ab57c7a28f4a0be4e434878a8ed639c874ce63ca": true, // shields-500
	"9885fd539607e9a9e0580a01669c86b80d8acf413c892aa0a27faa66a03e5b0b": true, // shields-5000
	"0825048104c12c3af33b2edde04e1f80506d7302c635a0622ba395d394d72a57": true, // shields-5001
	"a506abbdeb9eb49698d949d8f40242c96f15725e6064762389370c0f95cfd40d": true, // staged-5000
	"cda350a4d6c3043a9757dc69ea1b5f91ba7f90db96221a2c52c580eb6c12691d": true, // two-ships
	"ce213777be51c6ccdc87241b3ad19e4552a6e85dec129e458e90cf683f60b38f": true, // two-unarmed
	"e2d37304b96994ca18962d4069c2c5b284b319894a70e955601010721bf27d80": true, // two-ships-first-unarmed
	"6adf6558d8b5d7e56847815dd61a820af6f2abb14e57308ec07c29b2af5c80ab": true, // unarmed
	"f573166d1fb9d81150ed0bd7c3662ac29b81b9b87bbab3e533b087e12acba8b2": true, // cloak-0.33
	"6fb40f43844fea803cddd9dbf48a13a877f255bc08ecc2372240b4f880d3abb3": true, // cloak-0.66
	"b67cc0258a5cc480214aead6504558e3cc7c7f777e6c2b23cb6e9518a69125b2": true, // cloak-one-00
	"460c58021353b1df683fbcd1d8c594c7275dfb66a3af00f2a215e968d7b6224b": true, // cloak-diagnostic-hidden
	"660ab6543f4f7dc86649fca3e073c8eed61b67df434fb3f5d0eea4655dc2aaca": true, // hq-ship
	"e2c9d915af497c932af6bcae17333be7b839aa2d1902678d2442a5402e18f7b8": true, // no-ship
	"4ff97fe874b83d94736ee2cc2363fcd83f396bdd08df43aa4bb45ebeab20b6cb": true, // origin-ship
	"72603767480b63883154725b3577bd943ddf237f820d2595da008b8ab9316fdd": true, // no-missiles
	"bc5ce001c8d9ec10b5e581f1f7461aaa0a7d2a843eda3f72006e82d3037662f5": true, // many-missiles
	"fa76e4c2bcf5cfbb330c7cf89a87b76abacd8faf7743f26891b71121fdcd8ee3": true, // dead--1
	"67d5a034eedce11c40b66532d756213845be2cf1713a89fd4837a36304978785": true, // dead-2
	"de9d96c834c4d36c5900b800602ac3cf794d29294b0c6ca240c87e4a0d61509d": true, // dead-3
	"87712f910be21090caaa94f50eac1fb5c0e13b58106b258c87ada2fc620a6a16": true, // two-ships-first-dead
}
var lotteryInputs = map[string]bool{
	"1bec377b94b3365b342cb8e8cf28c3b2a3eefb7708e1726d2239a5b299d759cd": true, // lottery-all-clock-0
	"3f147d1686fde507e90e6c5fe8a546eb9226303363482909d5afad3ac6b6748f": true, // lottery-all-dead-recent
	"a4c0d408c25cb70098cbdb9be02e9ee5e611b08b0b339fd69188024bd88285ac": true, // lottery-all-dead-old
	"030880e23d7075f6243e01ccf34d3c5d1ebecf71ccc8471c54839d9be5ad34b5": true, // lottery-cloaked-players
	"740d7c8e798dc68ef7449c6b767de529fe2c77b10ed0132aef4be382c618a331": true, // lottery-dirty-free-slots
	"bf3d183281089a5b978f0ccd47eb8b7f538702c40199a29775fb514683a5131b": true, // lottery-selected-sector-mined
	"416709e0e0909d83e01724c444654b7a8c9f5810caad9fc5f8e0dba50f774ed7": true, // lottery-full-planets
	"b90ad49775f985dc201437ed9e3525e2c8c9d84f06a52aa5076c34735236bc8a": true, // lottery-selected-player-empty
	"e05bf8d905f04c76ea01d6bffa4015517b6fb198021e7e2153c8c52bd40fb2ef": true, // lottery-empty-players
	"60bc7a39ec61981bdb0133918a0b8a10752d1462d0350f103c85ef7512311ec3": true, // lottery-selected-sector-occupied
}
