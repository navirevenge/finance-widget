import Testing
@testable import FinanceKit

// Placeholder so CI has a test to run until #5 lands.
@Test func packageLoads() {
    #expect(!FinanceKit.version.isEmpty)
}
