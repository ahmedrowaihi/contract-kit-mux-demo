import Foundation

public struct CreateSummarizeJobRequest: Codable {
    public let passthrough: String?
    public let parameters: SummarizeJobParameters

    public init(
        passthrough: String? = nil,
        parameters: SummarizeJobParameters
    ) {
        self.passthrough = passthrough
        self.parameters = parameters
    }
}
