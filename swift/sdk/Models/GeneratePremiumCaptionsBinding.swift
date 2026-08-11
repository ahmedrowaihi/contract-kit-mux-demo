import Foundation

public struct GeneratePremiumCaptionsBinding: Codable {
    public let referenceId: String
    public let workflow: GeneratePremiumCaptionsBinding_Workflow
    public let inputs: [String]?
    public let params: GeneratePremiumCaptionsBindingParameters?

    public init(
        referenceId: String,
        workflow: GeneratePremiumCaptionsBinding_Workflow,
        inputs: [String]? = nil,
        params: GeneratePremiumCaptionsBindingParameters? = nil
    ) {
        self.referenceId = referenceId
        self.workflow = workflow
        self.inputs = inputs
        self.params = params
    }

    enum CodingKeys: String, CodingKey {
        case referenceId = "reference_id"
        case workflow
        case inputs
        case params
    }
}
