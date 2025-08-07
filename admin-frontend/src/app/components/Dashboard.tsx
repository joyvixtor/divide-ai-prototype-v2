'use client';

import React, { useState, useEffect } from 'react';
import {
  Box,
  Container,
  Typography,
  Grid,
  Card,
  CardContent,
  CardActions,
  Button,
  Chip,
  Dialog,
  DialogTitle,
  DialogContent,
  List,
  ListItem,
  ListItemText,
  AppBar,
  Toolbar,
  Badge,
} from '@mui/material';
import {
  Restaurant,
  People,
  AttachMoney,
  CheckCircle,
  Schedule,
} from '@mui/icons-material';

interface Table {
  id: number;
  tableNumber: number;
  capacity: number;
  status: 'available' | 'occupied' | 'maintenance';
  currentSession?: {
    id: string;
    clients: Client[];
    totalAmount: number;
    startedAt: string;
  };
}

interface Client {
  id: string;
  name: string;
  paymentStatus: 'pending' | 'paid';
  totalAmount: number;
  orders: Order[];
}

interface Order {
  id: string;
  itemName: string;
  quantity: number;
  price: number;
  status: 'pending' | 'preparing' | 'ready' | 'delivered';
}

const Dashboard: React.FC = () => {
  const [tables, setTables] = useState<Table[]>([]);
  const [selectedTable, setSelectedTable] = useState<Table | null>(null);
  const [dialogOpen, setDialogOpen] = useState(false);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  // Buscar dados das mesas da API
  useEffect(() => {
    const setMockTables = () => {
      const mockTables: Table[] = [
        {
          id: 1,
          tableNumber: 1,
          capacity: 4,
          status: 'occupied',
          currentSession: {
            id: 'sess_001',
            clients: [
              {
                id: 'client_1',
                name: 'Ana Silva',
                paymentStatus: 'paid',
                totalAmount: 45.80,
                orders: [
                  { id: 'order_1', itemName: 'Lasanha Bolonhesa', quantity: 1, price: 32.90, status: 'delivered' },
                  { id: 'order_2', itemName: 'Coca-Cola', quantity: 1, price: 6.90, status: 'delivered' },
                ],
              },
              {
                id: 'client_2',
                name: 'João Santos',
                paymentStatus: 'pending',
                totalAmount: 28.80,
                orders: [
                  { id: 'order_3', itemName: 'Salmão Grelhado', quantity: 1, price: 45.90, status: 'preparing' },
                ],
              },
            ],
            totalAmount: 74.60,
            startedAt: '2025-01-05T19:30:00Z',
          },
        },
        {
          id: 2,
          tableNumber: 2,
          capacity: 2,
          status: 'available',
        },
        {
          id: 3,
          tableNumber: 3,
          capacity: 6,
          status: 'occupied',
          currentSession: {
            id: 'sess_002',
            clients: [
              {
                id: 'client_3',
                name: 'Maria Oliveira',
                paymentStatus: 'pending',
                totalAmount: 22.90,
                orders: [
                  { id: 'order_4', itemName: 'Bruschetta', quantity: 1, price: 15.90, status: 'ready' },
                  { id: 'order_5', itemName: 'Suco de Laranja', quantity: 1, price: 8.90, status: 'delivered' },
                ],
              },
            ],
            totalAmount: 22.90,
            startedAt: '2025-01-05T20:15:00Z',
          },
        },
        {
          id: 4,
          tableNumber: 4,
          capacity: 4,
          status: 'available',
        },
        {
          id: 5,
          tableNumber: 5,
          capacity: 8,
          status: 'maintenance',
        },
      ];

      setTables(mockTables);
      setLoading(false);
      setError(null);
    };
    
    // Função para validação robusta do dado recebido
    const isValidTable = (table: any) => {
      return table && (typeof table.id !== 'undefined' || typeof table.table_number !== 'undefined');
    };

    // Tentar buscar dados reais da API primeiro
    const fetchTables = async () => {
      try {
        setLoading(true);
        setError(null);
        console.log('🔍 Tentando buscar dados da API...');
        const response = await fetch('http://localhost:8080/api/tables');
        if (response.ok) {
          const apiTables = await response.json();
          console.log('✅ Dados da API recebidos (bruto):', apiTables);
          // Validar se apiTables é um array
          if (!Array.isArray(apiTables)) {
            console.warn('❌ Dados da API não são um array:', apiTables);
            setMockTables();
            return;
          }
          // Filtrar apenas mesas válidas
          const validTables = apiTables.filter(isValidTable);
          if (validTables.length === 0) {
            console.warn('❌ Nenhuma mesa válida encontrada na API:', apiTables);
            setMockTables();
            return;
          }
          // Converter dados da API para o formato esperado pelo frontend
          const formattedTables: Table[] = validTables.map((apiTable: any, index: number) => {
            const tableId = apiTable.id || apiTable.table_number || `temp_${index}`;
            const tableNumber = apiTable.table_number ? parseInt(apiTable.table_number) : index + 1;
            const capacity = apiTable.capacity || 4;
            const status = apiTable.status === 'occupied' ? 'occupied' : 'available';
            let currentSession = undefined;
            if (apiTable.current_session && apiTable.current_session.id) {
              currentSession = {
                id: apiTable.current_session.id,
                clients: Array.isArray(apiTable.current_session.clients) ? apiTable.current_session.clients : [],
                totalAmount: apiTable.current_session.total_amount || 0,
                startedAt: apiTable.current_session.created_at || new Date().toISOString(),
              };
            }
            return {
              id: tableId,
              tableNumber: tableNumber,
              capacity: capacity,
              status: status,
              currentSession: currentSession,
            };
          });
          setTables(formattedTables);
        } else {
          console.error('❌ Erro ao buscar tabelas:', response.status);
          setError(`Erro HTTP: ${response.status}`);
          setMockTables();
        }
      } catch (error) {
        console.error('❌ Erro na requisição:', error);
        setError(error instanceof Error ? error.message : 'Erro desconhecido');
        setMockTables();
      } finally {
        setLoading(false);
      }
    };
    fetchTables();
    fetchTables();
  }, []);

  const handleTableClick = (table: Table) => {
    setSelectedTable(table);
    setDialogOpen(true);
  };

  const getStatusColor = (status: string) => {
    switch (status) {
      case 'available':
        return 'success';
      case 'occupied':
        return 'warning';
      case 'maintenance':
        return 'error';
      default:
        return 'default';
    }
  };

  const getStatusText = (status: string) => {
    switch (status) {
      case 'available':
        return 'Disponível';
      case 'occupied':
        return 'Ocupada';
      case 'maintenance':
        return 'Manutenção';
      default:
        return status;
    }
  };

  const getOrderStatusColor = (status: string) => {
    switch (status) {
      case 'pending':
        return 'warning';
      case 'preparing':
        return 'info';
      case 'ready':
        return 'success';
      case 'delivered':
        return 'default';
      default:
        return 'default';
    }
  };

  return (
    <Box sx={{ flexGrow: 1 }}>
      <AppBar position="static">
        <Toolbar>
          <Restaurant sx={{ mr: 2 }} />
          <Typography variant="h6" component="div" sx={{ flexGrow: 1 }}>
            Divide AI - Admin Dashboard
          </Typography>
          <Badge badgeContent={tables.filter(t => t.status === 'occupied').length} color="secondary">
            <People />
          </Badge>
        </Toolbar>
      </AppBar>

      <Container maxWidth="lg" sx={{ mt: 4, mb: 4 }}>
        <Typography variant="h4" gutterBottom>
          Gerenciamento de Mesas
        </Typography>

        {loading && (
          <Box display="flex" justifyContent="center" p={4}>
            <Typography variant="h6">Carregando mesas...</Typography>
          </Box>
        )}

        {error && (
          <Box p={2} mb={2} bgcolor="error.light" borderRadius={1}>
            <Typography color="error">
              ⚠️ Erro ao carregar dados: {error}
            </Typography>
            <Typography variant="body2">
              Usando dados de demonstração.
            </Typography>
          </Box>
        )}

        {!loading && (
          <Grid container spacing={3}>
          {tables.length > 0 && tables.map((table) => {
            // Validação extra para garantir que table existe e tem propriedades necessárias
            if (!table || typeof table.id === 'undefined' || typeof table.tableNumber === 'undefined') {
              console.warn('Table inválida detectada (frontend):', table);
              return null;
            }
            return (
              <Grid item xs={12} sm={6} md={4} key={table.id}>
                <Card
                  sx={{
                    cursor: 'pointer',
                    '&:hover': { boxShadow: 4 },
                    height: '100%',
                  }}
                  onClick={() => handleTableClick(table)}
                >
                  <CardContent>
                    <Box display="flex" justifyContent="space-between" alignItems="center" mb={2}>
                      <Typography variant="h5" component="div">
                        Mesa {table.tableNumber || 'N/A'}
                      </Typography>
                      <Chip
                        label={getStatusText(table.status || 'available')}
                        color={getStatusColor(table.status || 'available') as any}
                        size="small"
                      />
                    </Box>

                    <Typography color="text.secondary" gutterBottom>
                      Capacidade: {table.capacity || 4} pessoas
                    </Typography>

                    {table.currentSession && (
                      <Box>
                        <Typography variant="body2" color="text.secondary">
                          Clientes: {table.currentSession.clients?.length || 0}
                        </Typography>
                        <Typography variant="body2" color="text.secondary">
                          Total: R$ {(table.currentSession.totalAmount || 0).toFixed(2)}
                        </Typography>
                        <Typography variant="body2" color="text.secondary">
                          Pagos: {table.currentSession.clients?.filter(c => c.paymentStatus === 'paid').length || 0}/{table.currentSession.clients?.length || 0}
                        </Typography>
                      </Box>
                    )}
                  </CardContent>

                  <CardActions>
                    <Button size="small" color="primary">
                      Ver Detalhes
                    </Button>
                  </CardActions>
                </Card>
              </Grid>
            );
          }).filter(Boolean)}
        </Grid>
        )}
      </Container>

      {/* Dialog de detalhes da mesa */}
      <Dialog
        open={dialogOpen}
        onClose={() => setDialogOpen(false)}
        maxWidth="md"
        fullWidth
      >
        <DialogTitle>
          Mesa {selectedTable?.tableNumber} - Detalhes da Sessão
        </DialogTitle>
        <DialogContent>
          {selectedTable?.currentSession ? (
            <Box>
              <Typography variant="h6" gutterBottom>
                Clientes na Mesa
              </Typography>
              
              {selectedTable.currentSession.clients.map((client) => (
                <Card key={client.id} sx={{ mb: 2 }}>
                  <CardContent>
                    <Box display="flex" justifyContent="space-between" alignItems="center" mb={1}>
                      <Typography variant="h6">{client.name}</Typography>
                      <Chip
                        icon={client.paymentStatus === 'paid' ? <CheckCircle /> : <Schedule />}
                        label={client.paymentStatus === 'paid' ? 'Pago' : 'Pendente'}
                        color={client.paymentStatus === 'paid' ? 'success' : 'warning'}
                        size="small"
                      />
                    </Box>
                    
                    <Typography variant="body2" color="text.secondary" gutterBottom>
                      Total: R$ {client.totalAmount.toFixed(2)}
                    </Typography>

                    <Typography variant="subtitle2" gutterBottom>
                      Pedidos:
                    </Typography>
                    
                    <List dense>
                      {client.orders.map((order) => (
                        <ListItem key={order.id} sx={{ pl: 0 }}>
                          <ListItemText
                            primary={`${order.quantity}x ${order.itemName}`}
                            secondary={
                              <Box display="flex" justifyContent="space-between" alignItems="center">
                                <span>R$ {order.price.toFixed(2)}</span>
                                <Chip
                                  label={order.status}
                                  color={getOrderStatusColor(order.status) as any}
                                  size="small"
                                />
                              </Box>
                            }
                          />
                        </ListItem>
                      ))}
                    </List>
                  </CardContent>
                </Card>
              ))}

              <Box mt={2}>
                <Typography variant="h6">
                  Total da Mesa: R$ {selectedTable.currentSession.totalAmount.toFixed(2)}
                </Typography>
                <Typography variant="body2" color="text.secondary">
                  Sessão iniciada em: {new Date(selectedTable.currentSession.startedAt).toLocaleString('pt-BR')}
                </Typography>
              </Box>
            </Box>
          ) : (
            <Typography>Mesa disponível - Nenhuma sessão ativa</Typography>
          )}
        </DialogContent>
      </Dialog>
    </Box>
  );
};

export default Dashboard;
