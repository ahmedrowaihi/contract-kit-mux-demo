import Foundation

public struct ListDimensionsResponse_Data: Codable {
    public let basic: [String]
    public let advanced: [String]

    public init(
        basic: [String],
        advanced: [String]
    ) {
        self.basic = basic
        self.advanced = advanced
    }
}
