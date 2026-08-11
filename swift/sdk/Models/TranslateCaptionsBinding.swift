import Foundation

public struct TranslateCaptionsBinding: Codable {
    public let referenceId: String
    public let workflow: TranslateCaptionsBinding_Workflow
    public let inputs: [String]?
    public let params: TranslateCaptionsBindingParameters

    public init(
        referenceId: String,
        workflow: TranslateCaptionsBinding_Workflow,
        inputs: [String]? = nil,
        params: TranslateCaptionsBindingParameters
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
