'use client';

import React, { useState, useEffect } from 'react';
import {
  Box,
  Container,
  Typography,
  Card,
  CardContent,
  CardMedia,
  CardActions,
  Button,
  Grid,
  Fab,
  Badge,
  Dialog,
  DialogTitle,
  DialogContent,
  DialogActions,
  List,
  ListItem,
  ListItemText,
  ListItemAvatar,
  Avatar,
  Chip,
  TextField,
  FormControlLabel,
  Checkbox,
  AppBar,
  Toolbar,
  IconButton,
  BottomNavigation,
  BottomNavigationAction,
  Divider,
  Paper,
} from '@mui/material';
import {
  QrCodeScanner,
  Restaurant,
  ShoppingCart,
  Receipt,
  Add,
  Remove,
  People,
  AttachMoney,
  Check,
  AccessTime,
} from '@mui/icons-material';

interface MenuItem {
  id: string;
  name: string;
  description: string;
  price: number;
  category: string;
  image?: string;
  preparationTime: number;
}

interface CartItem extends MenuItem {
  quantity: number;
  collaborators: string[];
}

interface SessionClient {
  id: string;
  name: string;
  paymentStatus: 'pending' | 'paid';
  totalAmount: number;
}

interface Order {
  id: string;
  itemName: string;
  quantity: number;
  price: number;
  clientName: string;
  collaborators: string[];
  status: 'pending' | 'preparing' | 'ready' | 'delivered';
  createdAt: string;
}

const ClientApp: React.FC = () => {
  const [currentView, setCurrentView] = useState<'scan' | 'menu' | 'cart' | 'session'>('scan');
  const [sessionCode, setSessionCode] = useState<string>('');
  const [clientName, setClientName] = useState<string>('');
  const [cart, setCart] = useState<CartItem[]>([]);
  const [sessionClients, setSessionClients] = useState<SessionClient[]>([]);
  const [sessionOrders, setSessionOrders] = useState<Order[]>([]);
  const [selectedItem, setSelectedItem] = useState<MenuItem | null>(null);
  const [itemDialogOpen, setItemDialogOpen] = useState(false);
  const [collaboratorDialogOpen, setCollaboratorDialogOpen] = useState(false);
  const [selectedCartItem, setSelectedCartItem] = useState<CartItem | null>(null);

  // Menu items mock
  const menuItems: MenuItem[] = [
    {
      id: '1',
      name: 'Bruschetta',
      description: 'Pão italiano com tomate, manjericão e queijo',
      price: 15.90,
      category: 'Entradas',
      preparationTime: 10,
    },
    {
      id: '2',
      name: 'Bolinho de Bacalhau',
      description: 'Porção com 6 unidades',
      price: 22.90,
      category: 'Entradas',
      preparationTime: 15,
    },
    {
      id: '3',
      name: 'Lasanha Bolonhesa',
      description: 'Lasanha tradicional com molho bolonhesa',
      price: 32.90,
      category: 'Pratos Principais',
      preparationTime: 25,
    },
    {
      id: '4',
      name: 'Salmão Grelhado',
      description: 'Salmão com legumes e arroz',
      price: 45.90,
      category: 'Pratos Principais',
      preparationTime: 20,
    },
    {
      id: '5',
      name: 'Coca-Cola',
      description: 'Refrigerante 350ml',
      price: 6.90,
      category: 'Bebidas',
      preparationTime: 2,
    },
    {
      id: '6',
      name: 'Suco de Laranja',
      description: 'Suco natural 300ml',
      price: 8.90,
      category: 'Bebidas',
      preparationTime: 5,
    },
  ];

  // Mock data for session
  useEffect(() => {
    if (sessionCode) {
      setSessionClients([
        { id: '1', name: 'Ana Silva', paymentStatus: 'paid', totalAmount: 45.80 },
        { id: '2', name: 'João Santos', paymentStatus: 'pending', totalAmount: 28.80 },
        { id: '3', name: clientName, paymentStatus: 'pending', totalAmount: 0 },
      ]);

      setSessionOrders([
        {
          id: '1',
          itemName: 'Lasanha Bolonhesa',
          quantity: 1,
          price: 32.90,
          clientName: 'Ana Silva',
          collaborators: [],
          status: 'delivered',
          createdAt: '2025-01-05T19:30:00Z',
        },
        {
          id: '2',
          itemName: 'Coca-Cola',
          quantity: 1,
          price: 6.90,
          clientName: 'Ana Silva',
          collaborators: ['João Santos'],
          status: 'delivered',
          createdAt: '2025-01-05T19:32:00Z',
        },
      ]);
    }
  }, [sessionCode, clientName]);

  const handleScanQR = () => {
    // Simular escaneamento de QR Code
    const mockQRCode = 'QR_TABLE_001';
    const mockSessionCode = 'sess_001';
    
    setSessionCode(mockSessionCode);
    setCurrentView('menu');
  };

  const handleJoinSession = () => {
    if (clientName.trim()) {
      setCurrentView('menu');
    }
  };

  const addToCart = (item: MenuItem, quantity: number = 1) => {
    const existingItem = cart.find(cartItem => cartItem.id === item.id);
    
    if (existingItem) {
      setCart(cart.map(cartItem =>
        cartItem.id === item.id
          ? { ...cartItem, quantity: cartItem.quantity + quantity }
          : cartItem
      ));
    } else {
      setCart([...cart, { ...item, quantity, collaborators: [] }]);
    }
  };

  const removeFromCart = (itemId: string) => {
    setCart(cart.filter(item => item.id !== itemId));
  };

  const updateCartItemQuantity = (itemId: string, quantity: number) => {
    if (quantity <= 0) {
      removeFromCart(itemId);
      return;
    }
    
    setCart(cart.map(item =>
      item.id === itemId ? { ...item, quantity } : item
    ));
  };

  const getTotalPrice = () => {
    return cart.reduce((total, item) => total + (item.price * item.quantity), 0);
  };

  const getItemsByCategory = (category: string) => {
    return menuItems.filter(item => item.category === category);
  };

  const categories = [...new Set(menuItems.map(item => item.category))];

  const handleCollaboratorToggle = (clientId: string) => {
    if (!selectedCartItem) return;

    const updatedCart = cart.map(item => {
      if (item.id === selectedCartItem.id) {
        const collaborators = item.collaborators.includes(clientId)
          ? item.collaborators.filter(id => id !== clientId)
          : [...item.collaborators, clientId];
        return { ...item, collaborators };
      }
      return item;
    });

    setCart(updatedCart);
    setSelectedCartItem(updatedCart.find(item => item.id === selectedCartItem.id) || null);
  };

  const renderScanView = () => (
    <Box
      display="flex"
      flexDirection="column"
      alignItems="center"
      justifyContent="center"
      minHeight="80vh"
      textAlign="center"
      p={3}
    >
      <QrCodeScanner sx={{ fontSize: 120, color: 'primary.main', mb: 3 }} />
      <Typography variant="h4" gutterBottom>
        Bem-vindo ao Divide AI
      </Typography>
      <Typography variant="body1" color="text.secondary" mb={4}>
        Escaneie o QR Code da mesa para começar
      </Typography>
      
      <Button
        variant="contained"
        size="large"
        startIcon={<QrCodeScanner />}
        onClick={handleScanQR}
        sx={{ mb: 3 }}
      >
        Escanear QR Code
      </Button>

      <TextField
        label="Seu nome"
        variant="outlined"
        fullWidth
        value={clientName}
        onChange={(e) => setClientName(e.target.value)}
        sx={{ mb: 2, maxWidth: 300 }}
      />

      <Button
        variant="outlined"
        onClick={handleJoinSession}
        disabled={!clientName.trim()}
      >
        Entrar na Sessão
      </Button>
    </Box>
  );

  const renderMenuView = () => (
    <Container maxWidth="md" sx={{ py: 2 }}>
      {categories.map(category => (
        <Box key={category} mb={4}>
          <Typography variant="h5" gutterBottom color="primary">
            {category}
          </Typography>
          <Grid container spacing={2}>
            {getItemsByCategory(category).map(item => (
              <Grid item xs={12} sm={6} key={item.id}>
                <Card>
                  <CardContent>
                    <Typography variant="h6" gutterBottom>
                      {item.name}
                    </Typography>
                    <Typography variant="body2" color="text.secondary" mb={1}>
                      {item.description}
                    </Typography>
                    <Box display="flex" justifyContent="space-between" alignItems="center">
                      <Typography variant="h6" color="primary">
                        R$ {item.price.toFixed(2)}
                      </Typography>
                      <Chip
                        icon={<AccessTime />}
                        label={`${item.preparationTime}min`}
                        size="small"
                        variant="outlined"
                      />
                    </Box>
                  </CardContent>
                  <CardActions>
                    <Button
                      size="small"
                      onClick={() => {
                        setSelectedItem(item);
                        setItemDialogOpen(true);
                      }}
                    >
                      Ver Detalhes
                    </Button>
                    <Button
                      size="small"
                      variant="contained"
                      onClick={() => addToCart(item)}
                    >
                      Adicionar
                    </Button>
                  </CardActions>
                </Card>
              </Grid>
            ))}
          </Grid>
        </Box>
      ))}
    </Container>
  );

  const renderCartView = () => (
    <Container maxWidth="md" sx={{ py: 2 }}>
      <Typography variant="h5" gutterBottom>
        Meu Carrinho
      </Typography>
      
      {cart.length === 0 ? (
        <Box textAlign="center" py={4}>
          <ShoppingCart sx={{ fontSize: 80, color: 'grey.400', mb: 2 }} />
          <Typography variant="h6" color="text.secondary">
            Seu carrinho está vazio
          </Typography>
        </Box>
      ) : (
        <>
          {cart.map(item => (
            <Card key={item.id} sx={{ mb: 2 }}>
              <CardContent>
                <Box display="flex" justifyContent="space-between" alignItems="start">
                  <Box flex={1}>
                    <Typography variant="h6">{item.name}</Typography>
                    <Typography variant="body2" color="text.secondary" mb={1}>
                      R$ {item.price.toFixed(2)} cada
                    </Typography>
                    
                    {item.collaborators.length > 0 && (
                      <Box mb={1}>
                        <Typography variant="caption" color="text.secondary">
                          Dividindo com: {item.collaborators.join(', ')}
                        </Typography>
                      </Box>
                    )}
                  </Box>
                  
                  <Box display="flex" alignItems="center" gap={1}>
                    <IconButton
                      size="small"
                      onClick={() => updateCartItemQuantity(item.id, item.quantity - 1)}
                    >
                      <Remove />
                    </IconButton>
                    <Typography variant="h6" sx={{ minWidth: 30, textAlign: 'center' }}>
                      {item.quantity}
                    </Typography>
                    <IconButton
                      size="small"
                      onClick={() => updateCartItemQuantity(item.id, item.quantity + 1)}
                    >
                      <Add />
                    </IconButton>
                  </Box>
                </Box>
                
                <Box display="flex" justifyContent="space-between" alignItems="center" mt={2}>
                  <Button
                    size="small"
                    onClick={() => {
                      setSelectedCartItem(item);
                      setCollaboratorDialogOpen(true);
                    }}
                  >
                    Dividir Conta
                  </Button>
                  
                  <Typography variant="h6" color="primary">
                    R$ {(item.price * item.quantity).toFixed(2)}
                  </Typography>
                </Box>
              </CardContent>
            </Card>
          ))}
          
          <Paper sx={{ p: 2, mt: 3 }}>
            <Box display="flex" justifyContent="space-between" alignItems="center">
              <Typography variant="h6">Total:</Typography>
              <Typography variant="h5" color="primary">
                R$ {getTotalPrice().toFixed(2)}
              </Typography>
            </Box>
            <Button
              variant="contained"
              fullWidth
              size="large"
              sx={{ mt: 2 }}
              onClick={() => {
                // Simular envio do pedido
                alert('Pedido enviado com sucesso!');
                setCart([]);
              }}
            >
              Fazer Pedido
            </Button>
          </Paper>
        </>
      )}
    </Container>
  );

  const renderSessionView = () => (
    <Container maxWidth="md" sx={{ py: 2 }}>
      <Typography variant="h5" gutterBottom>
        Mesa {sessionCode}
      </Typography>
      
      <Typography variant="h6" gutterBottom sx={{ mt: 3 }}>
        Clientes na Mesa
      </Typography>
      
      {sessionClients.map(client => (
        <Card key={client.id} sx={{ mb: 1 }}>
          <CardContent sx={{ py: 1 }}>
            <Box display="flex" justifyContent="space-between" alignItems="center">
              <Typography variant="body1">{client.name}</Typography>
              <Box display="flex" alignItems="center" gap={1}>
                <Typography variant="body2">
                  R$ {client.totalAmount.toFixed(2)}
                </Typography>
                <Chip
                  icon={client.paymentStatus === 'paid' ? <Check /> : <AccessTime />}
                  label={client.paymentStatus === 'paid' ? 'Pago' : 'Pendente'}
                  color={client.paymentStatus === 'paid' ? 'success' : 'warning'}
                  size="small"
                />
              </Box>
            </Box>
          </CardContent>
        </Card>
      ))}
      
      <Typography variant="h6" gutterBottom sx={{ mt: 3 }}>
        Pedidos da Mesa
      </Typography>
      
      {sessionOrders.map(order => (
        <Card key={order.id} sx={{ mb: 1 }}>
          <CardContent sx={{ py: 1 }}>
            <Box display="flex" justifyContent="space-between" alignItems="start">
              <Box>
                <Typography variant="body1">
                  {order.quantity}x {order.itemName}
                </Typography>
                <Typography variant="caption" color="text.secondary">
                  {order.clientName}
                  {order.collaborators.length > 0 && 
                    ` + ${order.collaborators.join(', ')}`
                  }
                </Typography>
              </Box>
              <Box textAlign="right">
                <Typography variant="body2">
                  R$ {order.price.toFixed(2)}
                </Typography>
                <Chip
                  label={order.status}
                  size="small"
                  color={order.status === 'delivered' ? 'success' : 'default'}
                />
              </Box>
            </Box>
          </CardContent>
        </Card>
      ))}
    </Container>
  );

  if (currentView === 'scan') {
    return renderScanView();
  }

  return (
    <Box>
      <AppBar position="sticky">
        <Toolbar>
          <Restaurant sx={{ mr: 2 }} />
          <Typography variant="h6" component="div" sx={{ flexGrow: 1 }}>
            Mesa {sessionCode} - {clientName}
          </Typography>
        </Toolbar>
      </AppBar>

      <Box pb={7}>
        {currentView === 'menu' && renderMenuView()}
        {currentView === 'cart' && renderCartView()}
        {currentView === 'session' && renderSessionView()}
      </Box>

      {/* Bottom Navigation */}
      <BottomNavigation
        value={currentView}
        onChange={(_, newValue) => setCurrentView(newValue)}
        sx={{
          position: 'fixed',
          bottom: 0,
          left: 0,
          right: 0,
          borderTop: 1,
          borderColor: 'divider',
        }}
      >
        <BottomNavigationAction
          label="Menu"
          value="menu"
          icon={<Restaurant />}
        />
        <BottomNavigationAction
          label="Carrinho"
          value="cart"
          icon={
            <Badge badgeContent={cart.length} color="secondary">
              <ShoppingCart />
            </Badge>
          }
        />
        <BottomNavigationAction
          label="Mesa"
          value="session"
          icon={<People />}
        />
      </BottomNavigation>

      {/* Dialog for item details */}
      <Dialog
        open={itemDialogOpen}
        onClose={() => setItemDialogOpen(false)}
        maxWidth="sm"
        fullWidth
      >
        {selectedItem && (
          <>
            <DialogTitle>{selectedItem.name}</DialogTitle>
            <DialogContent>
              <Typography paragraph>{selectedItem.description}</Typography>
              <Box display="flex" justifyContent="space-between" alignItems="center">
                <Typography variant="h6" color="primary">
                  R$ {selectedItem.price.toFixed(2)}
                </Typography>
                <Chip
                  icon={<AccessTime />}
                  label={`${selectedItem.preparationTime}min`}
                  variant="outlined"
                />
              </Box>
            </DialogContent>
            <DialogActions>
              <Button onClick={() => setItemDialogOpen(false)}>
                Cancelar
              </Button>
              <Button
                variant="contained"
                onClick={() => {
                  addToCart(selectedItem);
                  setItemDialogOpen(false);
                }}
              >
                Adicionar ao Carrinho
              </Button>
            </DialogActions>
          </>
        )}
      </Dialog>

      {/* Dialog for collaborators */}
      <Dialog
        open={collaboratorDialogOpen}
        onClose={() => setCollaboratorDialogOpen(false)}
        maxWidth="sm"
        fullWidth
      >
        <DialogTitle>Dividir Conta</DialogTitle>
        <DialogContent>
          {selectedCartItem && (
            <>
              <Typography variant="h6" gutterBottom>
                {selectedCartItem.name}
              </Typography>
              <Typography variant="body2" color="text.secondary" gutterBottom>
                Selecione com quem você quer dividir este item:
              </Typography>
              
              {sessionClients
                .filter(client => client.name !== clientName)
                .map(client => (
                  <FormControlLabel
                    key={client.id}
                    control={
                      <Checkbox
                        checked={selectedCartItem.collaborators.includes(client.name)}
                        onChange={() => handleCollaboratorToggle(client.name)}
                      />
                    }
                    label={client.name}
                  />
                ))}
            </>
          )}
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setCollaboratorDialogOpen(false)}>
            Fechar
          </Button>
        </DialogActions>
      </Dialog>
    </Box>
  );
};

export default ClientApp;
