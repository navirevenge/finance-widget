// swift-tools-version: 6.0
import PackageDescription

let package = Package(
    name: "FinanceKit",
    platforms: [.iOS(.v17), .macOS(.v14)],
    products: [
        .library(name: "FinanceKit", targets: ["FinanceKit"]),
    ],
    targets: [
        .target(
            name: "FinanceKit",
            // .copy keeps the bytes identical to contract/dashboard.sample.json (CI checks this).
            resources: [.copy("Resources/sample.json")]
        ),
        .testTarget(name: "FinanceKitTests", dependencies: ["FinanceKit"]),
    ]
)
