import Foundation

public extension AskQuestionsAPI {
    /// POST /robots/v0/jobs/ask-questions
    func createAskQuestionsJob(
        body: CreateAskQuestionsJobRequest
    ) async throws -> AskQuestionsJobResponse {
        return try await self.createAskQuestionsJob(body: body, options: RequestOptions())
    }

    /// POST /robots/v0/jobs/ask-questions
    func createAskQuestionsJobWithResponse(
        body: CreateAskQuestionsJobRequest
    ) async throws -> (AskQuestionsJobResponse, HTTPURLResponse) {
        return try await self.createAskQuestionsJobWithResponse(body: body, options: RequestOptions())
    }

    /// GET /robots/v0/jobs/ask-questions/{JOB_ID}
    func getAskQuestionsJob(
        JOBID: String
    ) async throws -> AskQuestionsJobResponse {
        return try await self.getAskQuestionsJob(JOBID: JOBID, options: RequestOptions())
    }

    /// GET /robots/v0/jobs/ask-questions/{JOB_ID}
    func getAskQuestionsJobWithResponse(
        JOBID: String
    ) async throws -> (AskQuestionsJobResponse, HTTPURLResponse) {
        return try await self.getAskQuestionsJobWithResponse(JOBID: JOBID, options: RequestOptions())
    }
}
