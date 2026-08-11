import Foundation

public struct EditCaptionsBinding: Codable {
    public let referenceId: String
    public let workflow: EditCaptionsBinding_Workflow
    public let inputs: [String]?
    public let params: EditCaptionsBindingParameters?

    public init(
        referenceId: String,
        workflow: EditCaptionsBinding_Workflow,
        inputs: [String]? = nil,
        params: EditCaptionsBindingParameters? = nil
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
