import Foundation

public struct CreateFindScenesJobRequest: Codable {
    public let passthrough: String?
    public let parameters: FindScenesJobParameters

    public init(
        passthrough: String? = nil,
        parameters: FindScenesJobParameters
    ) {
        self.passthrough = passthrough
        self.parameters = parameters
    }
}
