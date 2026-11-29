// swift-tools-version: 6.0
import PackageDescription

let package = Package(
    name: "FinanceKit",
    platforms: [.iOS(.v17), .macOS(.v14)],
    products: [
        .library(name: "FinanceKit", targets: ["FinanceKit"]),
    ],
    targets: [
        .target(name: "FinanceKit"),
        .testTarget(name: "FinanceKitTests", dependencies: ["FinanceKit"]),
    ]
)
