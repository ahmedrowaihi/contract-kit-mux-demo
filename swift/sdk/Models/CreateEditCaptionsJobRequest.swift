import Foundation

public struct CreateEditCaptionsJobRequest: Codable {
    public let passthrough: String?
    public let parameters: EditCaptionsJobParameters

    public init(
        passthrough: String? = nil,
        parameters: EditCaptionsJobParameters
    ) {
        self.passthrough = passthrough
        self.parameters = parameters
    }
}
