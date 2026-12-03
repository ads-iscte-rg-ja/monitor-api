package agentv1

// Limites que fazem parte do contrato (ver o comentário inicial de agent.proto).
// Escrito à mão: o buf não gera nem apaga este ficheiro.
const (
	// MaxMessageBytes é o tamanho máximo de uma mensagem, codificada: um registo nos limites
	// (16 KiB + 64 KiB + 32 KiB) e a identificação cabem com folga. Um LogRequest maior é um
	// registo inválido: o cliente recusa-o sem o enviar (o gRPC responderia RESOURCE_EXHAUSTED).
	MaxMessageBytes = 256 << 10
	// MinLeaseSeconds e MaxLeaseSeconds limitam RegisterRequest.lease_seconds.
	MinLeaseSeconds = 1
	MaxLeaseSeconds = 300
	// LeaseMisses é o número de leases sem renovação ao fim do qual a instância é dada como perdida.
	LeaseMisses = 3
	// MaxSdkFieldBytes limita Sdk.name e Sdk.version.
	MaxSdkFieldBytes = 50
)
