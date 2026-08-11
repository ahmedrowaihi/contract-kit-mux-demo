import Foundation

public struct AskQuestionsBinding: Codable {
    public let referenceId: String
    public let workflow: AskQuestionsBinding_Workflow
    public let inputs: [String]?
    public let params: AskQuestionsBindingParameters

    public init(
        referenceId: String,
        workflow: AskQuestionsBinding_Workflow,
        inputs: [String]? = nil,
        params: AskQuestionsBindingParameters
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
