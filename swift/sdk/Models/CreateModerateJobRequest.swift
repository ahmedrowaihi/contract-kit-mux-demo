import Foundation

public struct CreateModerateJobRequest: Codable {
    public let passthrough: String?
    public let parameters: ModerateJobParameters

    public init(
        passthrough: String? = nil,
        parameters: ModerateJobParameters
    ) {
        self.passthrough = passthrough
        self.parameters = parameters
    }
}
